# Capture IR-200 USB audio on Windows

This package supplies the host audio transport for [response measurement](../README.md). It is available for 64-bit Windows. The shared response package remains available on the website API and on other platforms.

Connect the pedal over USB, install the BOSS IR-200 driver, and set the pedal to VENDOR USB mode. In Windows, set the playback endpoint `DRY (IR-200)` and recording endpoint `EFX (IR-200)` to stereo at 44.1 kHz. Keep the Windows endpoint names as installed by the driver. The connector uses these two endpoints in shared mode and requires both endpoints to belong to the same pedal. It reports a missing or ambiguous match. A host holding an endpoint in exclusive mode can prevent capture.

The following example assumes an open MIDI session and a context from the caller. The transport duplicates playback across both channels and returns recorded left and right samples. Reduce speaker or headphone monitoring before running a test. If the pedal's own input or other applications contribute audio to the route, that audio can appear in the capture. Keep Windows volume settings fixed when comparing captures.

```go
stimulus, err := response.FocusedBass(0.020)
if err != nil {
    return err
}
memory, measured, err := session.MeasureLive(ctx, wasapi.Transport{}, stimulus, response.Options{
    Repeat: true,
})
if err != nil {
    return err
}
```

The connector opens and closes its streams for each capture. It uses playback and capture timestamps to align the recording to playback start. The analyzer's settling interval covers route latency. Cancellation stops the streams before returning. Audio interruptions such as dropped packets, loss of the endpoint, and playback underruns return errors. Only one capture can run at a time in the process.

The connector leaves the patch, routing, and Windows device settings unchanged. Use the platform-independent response package directly to analyze recorded PCM on the website API.
