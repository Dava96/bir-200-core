//go:build windows && (amd64 || arm64)

package wasapi

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/Dava96/bir-200-core/response"
	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
)

type audioClock struct{ ole.IUnknown }
type audioClockVtbl struct {
	ole.IUnknownVtbl
	getFrequency       uintptr
	getPosition        uintptr
	getCharacteristics uintptr
}

func (clock *audioClock) frequency() (value uint64, err error) {
	v := (*audioClockVtbl)(unsafe.Pointer(clock.RawVTable))
	hr, _, _ := syscall.SyscallN(v.getFrequency, uintptr(unsafe.Pointer(clock)), uintptr(unsafe.Pointer(&value)))
	if hr != 0 {
		err = ole.NewError(hr)
	}
	runtime.KeepAlive(clock)
	return value, err
}

func (clock *audioClock) position() (position, ticks uint64, err error) {
	v := (*audioClockVtbl)(unsafe.Pointer(clock.RawVTable))
	hr, _, _ := syscall.SyscallN(v.getPosition, uintptr(unsafe.Pointer(clock)), uintptr(unsafe.Pointer(&position)), uintptr(unsafe.Pointer(&ticks)))
	if hr != 0 {
		err = ole.NewError(hr)
	}
	runtime.KeepAlive(clock)
	return position, ticks, err
}

type duplex struct {
	render, capture *wca.IAudioClient
	source          *wca.IAudioCaptureClient
	sink            *wca.IAudioRenderClient
	clock           *audioClock
	capacity        uint32
	rate            int
	clockRate       uint64
}

func openDuplex(render, capture *wca.IAudioClient, rate int) (*duplex, error) {
	stream := &duplex{render: render, capture: capture, rate: rate}
	if err := stream.services(); err != nil {
		stream.close()
		return nil, err
	}
	return stream, nil
}

func (stream *duplex) services() error {
	if err := stream.render.GetBufferSize(&stream.capacity); err != nil {
		return fmt.Errorf("DRY buffer size: %w", err)
	}
	if err := stream.render.GetService(wca.IID_IAudioRenderClient, &stream.sink); err != nil {
		return fmt.Errorf("DRY render service: %w", err)
	}
	if err := stream.capture.GetService(wca.IID_IAudioCaptureClient, &stream.source); err != nil {
		return fmt.Errorf("EFX capture service: %w", err)
	}
	if err := stream.render.GetService(iidAudioClock, &stream.clock); err != nil {
		return fmt.Errorf("DRY render clock: %w", err)
	}
	frequency, err := stream.clock.frequency()
	if err != nil {
		return fmt.Errorf("DRY clock rate: %w", err)
	}
	if frequency == 0 {
		return errors.New("DRY clock reported a zero frequency")
	}
	stream.clockRate = frequency
	return nil
}

func (stream *duplex) close() {
	if stream.clock != nil {
		stream.clock.Release()
	}
	if stream.source != nil {
		stream.source.Release()
	}
	if stream.sink != nil {
		stream.sink.Release()
	}
}

func (stream *duplex) record(ctx context.Context, request response.CaptureRequest) (result response.Capture, err error) {
	if err := ctx.Err(); err != nil {
		return result, err
	}
	result = response.Capture{SampleRate: stream.rate, Channels: [][]float64{make([]float64, request.Frames), make([]float64, request.Frames)}}
	ticker := time.NewTicker(serviceInterval)
	defer ticker.Stop()
	if err := stream.capture.Start(); err != nil {
		return result, fmt.Errorf("start EFX: %w", err)
	}
	defer func() { err = stopStream(err, stream.capture, "EFX") }()
	if err := stream.ready(ctx, ticker.C); err != nil {
		return result, err
	}
	cursor := 0
	if err := stream.write(request, stream.capacity, &cursor); err != nil {
		return result, err
	}
	if err := stream.render.Start(); err != nil {
		return result, fmt.Errorf("start DRY: %w", err)
	}
	defer func() { err = stopStream(err, stream.render, "DRY") }()

	var origin uint64
	var timeline captureTimeline
	lastData := time.Now()
	for timeline.written < request.Frames {
		if err := ctx.Err(); err != nil {
			return response.Capture{}, err
		}
		if err := stream.refill(request, &cursor); err != nil {
			return response.Capture{}, err
		}
		if origin == 0 {
			origin, err = stream.playbackOrigin()
			if err != nil {
				return response.Capture{}, err
			}
		}
		if origin != 0 {
			before := timeline.written
			if err := stream.drain(origin, result.Channels, &timeline); err != nil {
				return response.Capture{}, err
			}
			if timeline.written > before {
				lastData = time.Now()
			}
		}
		if timeline.written == request.Frames {
			break
		}
		if err := await(ctx, ticker.C, lastData); err != nil {
			return response.Capture{}, err
		}
	}
	return result, nil
}

func stopStream(previous error, client *wca.IAudioClient, name string) error {
	if err := client.Stop(); err != nil && previous == nil {
		return fmt.Errorf("stop %s: %w", name, err)
	}
	return previous
}

func await(ctx context.Context, ticks <-chan time.Time, lastData time.Time) error {
	if time.Since(lastData) > stalledAfter {
		return errors.New("IR-200 USB audio stalled")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ticks:
		return nil
	}
}

func (stream *duplex) ready(ctx context.Context, ticks <-chan time.Time) error {
	start := time.Now()
	for {
		frames, err := stream.packetSize()
		if err != nil {
			return err
		}
		if frames != 0 {
			return nil
		}
		if err := await(ctx, ticks, start); err != nil {
			return err
		}
	}
}

func (stream *duplex) playbackOrigin() (uint64, error) {
	position, qpc, err := stream.clock.position()
	if err != nil {
		return 0, fmt.Errorf("read DRY playback position: %w", err)
	}
	if position == 0 || qpc == 0 {
		return 0, nil
	}
	elapsed := position * ticksPerSecond / stream.clockRate
	if elapsed >= qpc {
		return 0, errors.New("invalid DRY playback timestamp")
	}
	return qpc - elapsed, nil
}

func (stream *duplex) refill(request response.CaptureRequest, cursor *int) error {
	var queued uint32
	if err := stream.render.GetCurrentPadding(&queued); err != nil {
		return fmt.Errorf("DRY playback padding: %w", err)
	}
	if queued == 0 {
		return errors.New("DRY playback underrun")
	}
	return stream.write(request, stream.capacity-queued, cursor)
}

func (stream *duplex) write(request response.CaptureRequest, frames uint32, cursor *int) error {
	if frames == 0 {
		return nil
	}
	var data *byte
	if err := stream.sink.GetBuffer(frames, &data); err != nil {
		return fmt.Errorf("get DRY playback buffer: %w", err)
	}
	var flags uint32
	if request.Silent || *cursor == request.Frames {
		flags = wca.AUDCLNT_BUFFERFLAGS_SILENT
	} else {
		playback := unsafe.Slice((*float32)(unsafe.Pointer(data)), stereo*int(frames))
		fillPlayback(playback, request, cursor)
	}
	if err := stream.sink.ReleaseBuffer(frames, flags); err != nil {
		return fmt.Errorf("write DRY playback: %w", err)
	}
	return nil
}

func fillPlayback(buffer []float32, request response.CaptureRequest, cursor *int) {
	frames := min(len(buffer)/stereo, request.Frames-*cursor)
	for i := range frames {
		sample := float32(request.Period[(*cursor+i)%len(request.Period)])
		offset := stereo * i
		buffer[offset], buffer[offset+1] = sample, sample
	}
	*cursor += frames
	clear(buffer[stereo*frames:])
}

func (stream *duplex) packetSize() (uint32, error) {
	var frames uint32
	if err := stream.source.GetNextPacketSize(&frames); err != nil {
		return 0, fmt.Errorf("get EFX packet size: %w", err)
	}
	return frames, nil
}

type captureTimeline struct {
	started bool
	start   uint64
	next    uint64
	written int
}

type capturePacket struct {
	data          *byte
	frames, flags uint32
	position, qpc uint64
}

func (stream *duplex) drain(origin uint64, channels [][]float64, timeline *captureTimeline) error {
	for timeline.written < len(channels[0]) {
		frames, err := stream.packetSize()
		if err != nil || frames == 0 {
			return err
		}
		var packet capturePacket
		if err := stream.source.GetBuffer(&packet.data, &packet.frames, &packet.flags, &packet.position, &packet.qpc); err != nil {
			return fmt.Errorf("get EFX packet: %w", err)
		}
		err = timeline.copyPacket(origin, stream.rate, channels, packet)
		release := stream.source.ReleaseBuffer(packet.frames)
		if err != nil {
			return err
		}
		if release != nil {
			return fmt.Errorf("release EFX packet: %w", release)
		}
	}
	return nil
}

func (timeline *captureTimeline) align(origin uint64, rate int, packet capturePacket) error {
	if packet.flags&wca.AUDCLNT_BUFFERFLAGS_TIMESTAMP_ERROR != 0 || packet.qpc == 0 {
		return errors.New("EFX timestamp is unavailable at playback start")
	}
	if packet.qpc >= origin {
		if (packet.qpc-origin)*uint64(rate) >= ticksPerSecond {
			return errors.New("EFX capture started after DRY playback")
		}
		timeline.start = packet.position
	} else {
		ticks := origin - packet.qpc
		timeline.start = packet.position + (ticks*uint64(rate)+ticksPerSecond/2)/ticksPerSecond
	}
	timeline.started = true
	return nil
}

func (timeline *captureTimeline) copyPacket(origin uint64, rate int, channels [][]float64, packet capturePacket) error {
	if !timeline.started {
		if err := timeline.align(origin, rate, packet); err != nil {
			return err
		}
	} else if packet.position != timeline.next {
		return errors.New("EFX packet position jumped during capture")
	}
	timeline.next = packet.position + uint64(packet.frames)
	if timeline.next <= timeline.start {
		return nil
	}
	if packet.flags&wca.AUDCLNT_BUFFERFLAGS_DATA_DISCONTINUITY != 0 {
		return errors.New("EFX capture discontinuity")
	}
	first := int(max(packet.position, timeline.start) - packet.position)
	limit := min(int(packet.frames)-first, len(channels[0])-timeline.written)
	if packet.flags&wca.AUDCLNT_BUFFERFLAGS_SILENT == 0 {
		if packet.data == nil {
			return errors.New("EFX returned an empty audio packet")
		}
		interleaved := unsafe.Slice((*float32)(unsafe.Pointer(packet.data)), stereo*int(packet.frames))
		for i := range limit {
			offset := stereo * (first + i)
			channels[0][timeline.written+i] = float64(interleaved[offset])
			channels[1][timeline.written+i] = float64(interleaved[offset+1])
		}
	}
	timeline.written += limit
	return nil
}
