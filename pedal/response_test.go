package pedal

import (
	"context"
	"testing"

	"github.com/Dava96/bir-200-core/response"
)

type responseTrampoline func(response.CaptureRequest) (response.Capture, error)

func (transport responseTrampoline) Capture(_ context.Context, request response.CaptureRequest) (response.Capture, error) {
	return transport(request)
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
