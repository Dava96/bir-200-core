//go:build windows && (amd64 || arm64)

// Package wasapi records the BOSS IR-200 over Windows USB audio.
package wasapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/Dava96/bir-200-core/response"
	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
)

const (
	containerIDProperty = 2
	playbackName        = "DRY (IR-200)"
	captureName         = "EFX (IR-200)"
	stereo              = 2
	floatBits           = 32
	floatBytes          = floatBits / 8
	ieeeFloat           = 3
	ticksPerSecond      = 10_000_000
	bufferDuration      = ticksPerSecond / 10
	serviceInterval     = 2 * time.Millisecond
	stalledAfter        = 2 * time.Second
	sFalse              = 1
)

var (
	captureLock       = make(chan struct{}, 1)
	iidAudioClock     = ole.NewGUID("{CD63314F-3FBA-4A1B-812C-EF96358728E7}")
	propVariantClear  = syscall.NewLazyDLL("ole32.dll").NewProc("PropVariantClear")
	propVariantToGUID = syscall.NewLazyDLL("propsys.dll").NewProc("PropVariantToGUID")
	containerIDKey    = wca.PROPERTYKEY{GUID: *ole.NewGUID("{8C7ED206-3F8A-4827-B3AB-AE9E1FAEFC6C}"), PID: containerIDProperty}
)

// Transport plays USB DRY and records USB EFX in stereo at 44.1 kHz.
// Its zero value is ready to use. It opens streams for one capture at a time.
// Connect the IR-200 in VENDOR USB mode with the BOSS driver installed.
type Transport struct{}

var _ response.Transport = Transport{}

// Capture implements [response.Transport] with the named IR-200 endpoints.
// Capture duplicates mono playback across both channels. It returns the
// recorded left and right channels in order. Playback may be audible.
func (Transport) Capture(ctx context.Context, request response.CaptureRequest) (response.Capture, error) {
	if err := ctx.Err(); err != nil {
		return response.Capture{}, err
	}
	if err := validateRequest(request); err != nil {
		return response.Capture{}, err
	}
	select {
	case captureLock <- struct{}{}:
		defer func() { <-captureLock }()
	default:
		return response.Capture{}, errors.New("an IR-200 USB audio capture is already running")
	}

	type result struct {
		capture response.Capture
		err     error
	}
	done := make(chan result)
	go func() {
		capture, err := captureAudio(ctx, request)
		done <- result{capture, err}
	}()
	finished := <-done
	return finished.capture, finished.err
}

func validateRequest(request response.CaptureRequest) error {
	if request.SampleRate != response.IR200SampleRate {
		return fmt.Errorf("IR-200 USB capture requires %d Hz", response.IR200SampleRate)
	}
	if request.Frames <= 0 {
		return errors.New("capture frame count must be positive")
	}
	if request.Silent {
		return nil
	}
	if len(request.Period) == 0 {
		return errors.New("playback period is empty")
	}
	for _, sample := range request.Period {
		if math.IsNaN(sample) || math.Abs(sample) > 1 {
			return errors.New("playback samples must be finite and within full scale")
		}
	}
	return nil
}

func captureAudio(ctx context.Context, request response.CaptureRequest) (response.Capture, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		var result *ole.OleError
		if !errors.As(err, &result) || result.Code() != sFalse {
			return response.Capture{}, fmt.Errorf("initialize Windows audio: %w", err)
		}
	}
	defer ole.CoUninitialize()
	var enumerator *wca.IMMDeviceEnumerator
	if err := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_INPROC_SERVER, wca.IID_IMMDeviceEnumerator, &enumerator); err != nil {
		return response.Capture{}, fmt.Errorf("open Windows audio endpoints: %w", err)
	}
	defer enumerator.Release()
	playback, err := findEndpoint(enumerator, wca.ERender, playbackName)
	if err != nil {
		return response.Capture{}, fmt.Errorf("%s: %w", playbackName, err)
	}
	defer playback.Release()
	recording, err := findEndpoint(enumerator, wca.ECapture, captureName)
	if err != nil {
		return response.Capture{}, fmt.Errorf("%s: %w", captureName, err)
	}
	defer recording.Release()
	if err := checkRoute(playback, recording); err != nil {
		return response.Capture{}, err
	}
	render, err := openStream(playback, playbackName, request.SampleRate)
	if err != nil {
		return response.Capture{}, err
	}
	defer render.Release()
	capture, err := openStream(recording, captureName, request.SampleRate)
	if err != nil {
		return response.Capture{}, err
	}
	defer capture.Release()
	stream, err := openDuplex(render, capture, request.SampleRate)
	if err != nil {
		return response.Capture{}, err
	}
	defer stream.close()
	return stream.record(ctx, request)
}

func endpointName(d *wca.IMMDevice) (string, error) {
	var store *wca.IPropertyStore
	if err := d.OpenPropertyStore(wca.STGM_READ, &store); err != nil {
		return "", err
	}
	defer store.Release()
	var value wca.PROPVARIANT
	if err := store.GetValue(&wca.PKEY_Device_FriendlyName, &value); err != nil {
		return "", err
	}
	if value.VT == ole.VT_LPWSTR && value.Val != 0 {
		return value.String(), nil
	}
	_, _, _ = propVariantClear.Call(uintptr(unsafe.Pointer(&value)))
	return "", nil
}

func findEndpoint(e *wca.IMMDeviceEnumerator, flow uint32, name string) (*wca.IMMDevice, error) {
	var devices *wca.IMMDeviceCollection
	if err := e.EnumAudioEndpoints(flow, wca.DEVICE_STATE_ACTIVE, &devices); err != nil {
		return nil, err
	}
	defer devices.Release()
	var count uint32
	if err := devices.GetCount(&count); err != nil {
		return nil, err
	}
	var found *wca.IMMDevice
	for index := range count {
		var device *wca.IMMDevice
		if err := devices.Item(index, &device); err != nil {
			if found != nil {
				found.Release()
			}
			return nil, err
		}
		actual, err := endpointName(device)
		if err != nil || actual != name {
			device.Release()
			continue
		}
		if found != nil {
			found.Release()
			device.Release()
			return nil, errors.New("multiple matching IR-200 endpoints")
		}
		found = device
	}
	if found == nil {
		return nil, errors.New("endpoint unavailable; check USB connection, VENDOR mode, the BOSS driver, and the endpoint name")
	}
	return found, nil
}

func deviceContainer(device *wca.IMMDevice) (ole.GUID, error) {
	var id ole.GUID
	var store *wca.IPropertyStore
	if err := device.OpenPropertyStore(wca.STGM_READ, &store); err != nil {
		return id, err
	}
	defer store.Release()
	var value wca.PROPVARIANT
	if err := store.GetValue(&containerIDKey, &value); err != nil {
		return id, err
	}
	hr, _, _ := propVariantToGUID.Call(uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&id)))
	_, _, _ = propVariantClear.Call(uintptr(unsafe.Pointer(&value)))
	if hr != 0 {
		return id, ole.NewError(hr)
	}
	if id == (ole.GUID{}) {
		return id, errors.New("audio endpoint has no device container")
	}
	return id, nil
}

func checkRoute(playback, recording *wca.IMMDevice) error {
	out, err := deviceContainer(playback)
	if err != nil {
		return fmt.Errorf("identify DRY endpoint: %w", err)
	}
	in, err := deviceContainer(recording)
	if err != nil {
		return fmt.Errorf("identify EFX endpoint: %w", err)
	}
	if out != in {
		return errors.New("DRY and EFX refer to different IR-200 devices")
	}
	return nil
}

func openStream(endpoint *wca.IMMDevice, name string, rate int) (*wca.IAudioClient, error) {
	var client *wca.IAudioClient
	if err := endpoint.Activate(wca.IID_IAudioClient, wca.CLSCTX_INPROC_SERVER, nil, &client); err != nil {
		return nil, fmt.Errorf("activate %s: %w", name, err)
	}
	if err := initialize(client, rate); err != nil {
		client.Release()
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	return client, nil
}

func initialize(client *wca.IAudioClient, rate int) error {
	var mix *wca.WAVEFORMATEX
	if err := client.GetMixFormat(&mix); err != nil {
		return err
	}
	configuredRate, channels := mix.NSamplesPerSec, mix.NChannels
	ole.CoTaskMemFree(uintptr(unsafe.Pointer(mix)))
	if channels != stereo || configuredRate != uint32(rate) {
		return fmt.Errorf("endpoint is set to %d channels at %d Hz, expected stereo %d Hz", channels, configuredRate, rate)
	}
	format := wca.WAVEFORMATEX{
		WFormatTag: ieeeFloat, NChannels: stereo, NSamplesPerSec: uint32(rate),
		NAvgBytesPerSec: uint32(rate) * stereo * floatBytes, NBlockAlign: stereo * floatBytes, WBitsPerSample: floatBits,
	}
	return client.Initialize(wca.AUDCLNT_SHAREMODE_SHARED, wca.AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM|wca.AUDCLNT_STREAMFLAGS_NOPERSIST, bufferDuration, 0, &format, nil)
}
