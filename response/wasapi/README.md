# Capture IR-200 USB audio on Windows

Use the `response/wasapi` package on 64-bit Windows to supply playback and recording to the response measurement package. [Response measurement guide](../README.md)

## Set up the pedal and Windows

1. Connect the IR-200 over USB, install the BOSS IR-200 driver, and set the pedal to **VENDOR** USB mode.
2. In Windows, set playback on **DRY (IR-200)** and recording on **EFX (IR-200)** to stereo at 44.1 kHz. Keep the endpoint names installed by the driver.
3. Lower speaker or headphone monitoring before capture. For comparable measurements, keep the Windows volumes fixed and keep unrelated audio out of the signal path.

Both endpoints must belong to the same pedal. The transport opens them in shared mode. If it reports a missing or ambiguous match, check the endpoint names and connected pedals. If an app has exclusive control of an endpoint, close that app before retrying.

## Capture a response

With an open MIDI session, pass `wasapi.Transport{}` to `MeasureLive`. The transport plays the same signal on both channels and records left and right in that order.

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

Run one capture at a time per process. The transport opens and closes the streams for each capture. It aligns the recording with playback and stops the streams on cancellation. Dropped packets, endpoint loss, and playback underruns return errors. The transport leaves patch settings, routing, and Windows settings unchanged.

To analyze existing recordings or use a different platform, use `response.Analyze` directly. [Analyze recordings](../README.md#analyze-recordings)
