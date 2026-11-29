//go:build windows && (amd64 || arm64)

package wasapi

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"github.com/Dava96/bir-200-core/response"
	"github.com/moutend/go-wca/pkg/wca"
)

const (
	firstFrame     = 2
	packetFrames   = 4
	firstPosition  = 100
	firstTimestamp = 100_000
	alignmentRate  = 50_000
	origin         = firstTimestamp + firstFrame*ticksPerSecond/alignmentRate
)

func TestPlaybackStopsAtRequestedFrame(t *testing.T) {
	request := response.CaptureRequest{Period: []float64{0.25, -0.5}, Frames: 3}
	cursor := 0
	data := make([]float32, 4)
	fillPlayback(data, request, &cursor)
	if expected := []float32{.25, .25, -.5, -.5}; !reflect.DeepEqual(data, expected) {
		t.Fatalf("first packet is %v, want %v", data, expected)
	}
	fillPlayback(data, request, &cursor)
	if expected := []float32{.25, .25, 0, 0}; !reflect.DeepEqual(data, expected) || cursor != request.Frames {
		t.Fatalf("final packet is %v at %d, want %v at %d", data, cursor, expected, request.Frames)
	}
}

func TestPacketAlignmentAndGap(t *testing.T) {
	timeline := captureTimeline{}
	pcm := []float32{0, 0, 1, -1, 2, -2, 3, -3}
	left, right := make([]float64, 4), make([]float64, 4)
	channels := [][]float64{left, right}
	if err := timeline.copyPacket(origin, alignmentRate, channels, capturePacket{
		data: (*byte)(unsafe.Pointer(&pcm[0])), frames: packetFrames, position: firstPosition, qpc: firstTimestamp,
	}); err != nil {
		t.Fatal(err)
	}
	if timeline.written != 2 || timeline.next != firstPosition+packetFrames || left[0] != 2 || right[1] != -3 {
		t.Fatalf("aligned samples are %v / %v, timeline %+v", left, right, timeline)
	}
	packet := capturePacket{frames: packetFrames, flags: wca.AUDCLNT_BUFFERFLAGS_SILENT, position: firstPosition + packetFrames + 1}
	if err := timeline.copyPacket(origin, alignmentRate, channels, packet); err == nil {
		t.Fatal("accepted a packet position gap")
	}
	packet.position--
	if err := timeline.copyPacket(origin, alignmentRate, channels, packet); err != nil || timeline.written != len(left) {
		t.Fatalf("could not append a silent packet: timeline %+v, error %v", timeline, err)
	}
}

func TestTimelineIgnoresTimestampJitterAfterPreroll(t *testing.T) {
	timeline := captureTimeline{}
	var pcm = []float32{1, -1, 2, -2, 3, -3, 4, -4}
	channels := [][]float64{make([]float64, 2), make([]float64, 2)}
	const start = firstTimestamp + (packetFrames+firstFrame)*ticksPerSecond/alignmentRate
	if err := timeline.copyPacket(start, alignmentRate, channels, capturePacket{
		frames: packetFrames, flags: wca.AUDCLNT_BUFFERFLAGS_DATA_DISCONTINUITY, position: firstPosition, qpc: firstTimestamp,
	}); err != nil || timeline.written != 0 {
		t.Fatalf("preroll: timeline %+v, error %v", timeline, err)
	}
	if err := timeline.copyPacket(start, alignmentRate, channels, capturePacket{
		data: (*byte)(unsafe.Pointer(&pcm[0])), frames: packetFrames, position: firstPosition + packetFrames, qpc: start + ticksPerSecond,
	}); err != nil || timeline.written != 2 || channels[0][0] != 3 || channels[1][1] != -4 {
		t.Fatalf("capture after timestamp jitter: channels %v, timeline %+v, error %v", channels, timeline, err)
	}
}

func TestCaptureRejectsInvalidAndCancelledRequests(t *testing.T) {
	if _, err := (Transport{}).Capture(context.Background(), response.CaptureRequest{SampleRate: 48000, Frames: 1, Silent: true}); err == nil {
		t.Fatal("accepted an unsupported sample rate")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Transport{}).Capture(ctx, response.CaptureRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled capture returned %v", err)
	}
}
