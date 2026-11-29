package pedal

import (
	"context"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/response"
)

type responseTrampoline func(response.CaptureRequest) (response.Capture, error)

func (transport responseTrampoline) Capture(_ context.Context, request response.CaptureRequest) (response.Capture, error) {
	return transport(request)
}

func TestMeasureLiveVerifiesPatchBeforeAnalysis(t *testing.T) {
	session, out := setup(t)
	stimulus, err := response.Broadband(0.02)
	if err != nil {
		t.Fatal(err)
	}
	takes := 0
	audio := responseTrampoline(func(request response.CaptureRequest) (response.Capture, error) {
		channel := make([]float64, request.Frames)
		channels := [][]float64{channel}
		if !request.Silent {
			takes++
			if takes == 2 {
				out.data[address{}] = []byte{0, 1}
				channels = append(channels, channel)
			}
		}
		return response.Capture{SampleRate: request.SampleRate, Channels: channels}, nil
	})
	_, _, err = session.MeasureLive(t.Context(), audio, stimulus, response.Options{Repeat: true})
	if err == nil || !strings.Contains(err.Error(), "selected memory changed from 1 to 2") {
		t.Fatalf("measurement error = %v, want memory change before analysis rejects mismatched channel counts", err)
	}
}

func TestMeasureLiveDetectsChangesWithoutWrites(t *testing.T) {
	for _, name := range []string{"unchanged", "changed selection", "changed edit buffer"} {
		t.Run(name, func(t *testing.T) {
			session, out := setup(t)
			stimulus, err := response.Broadband(0.02)
			if err != nil {
				t.Fatal(err)
			}
			audio := responseTrampoline(func(request response.CaptureRequest) (response.Capture, error) {
				samples := make([]float64, request.Frames)
				if !request.Silent {
					switch name {
					case "changed selection":
						out.data[address{}] = []byte{0, 1}
					case "changed edit buffer":
						out.data[patchAddress(editBuffer, 0)] = make([]byte, blocks[0].size)
						out.data[patchAddress(editBuffer, 0)][0] = 1
					}
					for i := range samples {
						samples[i] = request.Period[i%len(request.Period)]
					}
				}
				return response.Capture{SampleRate: request.SampleRate, Channels: [][]float64{samples}}, nil
			})
			memory, result, err := session.MeasureLive(t.Context(), audio, stimulus, response.Options{})
			if name == "unchanged" {
				if err != nil || memory != 1 || len(result.Channels) != 1 {
					t.Fatalf("memory = %d, channels = %d, err = %v", memory, len(result.Channels), err)
				}
			} else if err == nil || memory != 0 || len(result.Channels) != 0 {
				t.Fatalf("memory = %d, channels = %d, err = %v", memory, len(result.Channels), err)
			}
			if len(out.writes) != 0 {
				t.Fatalf("measurement wrote to the pedal: %v", out.writes)
			}
		})
	}
}
