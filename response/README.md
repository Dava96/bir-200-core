# Measure the IR-200 audio response

Use `response` to measure stereo magnitude, gain relative to a reference, or harmonic content at a chosen input level. It generates the playback signal and analyzes the recording. A host audio adapter supplies playback and recording. To preview amp and cabinet settings without a pedal, use the offline estimator. [Offline estimator](estimate/README.md)

## Capture the response

1. Route USB playback to **DRY** and record **EFX** in stereo at 44.1 kHz. On Windows, use the built-in adapter. [Windows USB audio setup](wasapi/README.md)
2. Choose a stimulus and input level. Keep the pedal controls, effects, audio routing, and system settings fixed throughout capture.
3. Call `session.MeasureLive` with an open MIDI session and a configured audio adapter. It reads the selected memory and edit buffer before and after capture without writing or recalling a patch. A change that you reverse between those two reads can escape detection.

```go
stimulus, err := response.Broadband(0.020)
if err != nil {
    return err
}
memory, measured, err := session.MeasureLive(ctx, audio, stimulus, response.Options{Repeat: true})
if err != nil {
    return err
}
left := measured.Channels[0].Curve()
```

For an audio-only setup, call `response.Measure`. To write an adapter, implement `response.Transport`. Play the period continuously for the requested frame count, or play zeros for a silence request. Duplicate the mono stimulus across playback channels to match the bench setup. Align frame zero with playback start. Return separate normalized sample slices in a consistent channel order. Use the same clock and gain for every request. Allow enough settling time for transport latency and the patch to reach steady output. Keep monitoring feedback out of the route and report device errors and audio dropouts. [Transport interface](capture.go)

## Analyze recordings

For existing recordings, use `Stimulus.Waveform` to get one playback period and `Stimulus.CaptureFrames` for the frame count. Pass the signal recording, matched silence, and optional independent repeat to `response.Analyze`. Use the same options to plan and analyze the recordings. Extended deep-bass analysis requires an independent repeat.

To compare captures, keep the stimulus, route, and host gain fixed. Use `Curve.Relative` to subtract the measured reference. A **THRU** reference can remove the common capture path from the magnitude. Capture each input level separately when measuring a nonlinear patch.

## Choose the playback signal

A stimulus defines the mono samples to play and the fast Fourier transform (FFT) bins to measure.

| Stimulus | Coverage | When to use it |
| --- | --- | --- |
| `Broadband` | 103 frequencies from 26.9 Hz to 16 kHz | Measure a baseline or compare tone controls. |
| `DenseBroadband` | Dense amp grid from 21.5 Hz to the last bin below 20 kHz | Capture calibration detail with less energy per tone at the same peak. |
| `FocusedBass` | 30 tones spanning 20.19–39.70 Hz at 0.673 Hz intervals | Give deep-bass tones more energy and use longer analysis windows. |
| `Sine` or `MeasureSines` | One tone per capture at the closest FFT bin | Measure the fundamental and harmonics through the tenth harmonic, below the Nyquist frequency. |

Use `Multisine` to select custom coherent bins or `FromPCM` to replay an existing periodic waveform. The built-in stimuli use deterministic phases. For repeat comparisons, retain the exact waveform because phase and per-tone energy affect nonlinear patches. Zero hertz on a plot marks an axis boundary outside the measured band.

## Interpret magnitude and harmonics

- **Default checks.** The analyzer reports the median level across three settled windows for each tone and channel. A usable bin must clear −105 dBFS and exceed the matched silence bin by at least 15 dB. Window spread and any repeat difference must stay at or below 0.75 dB.
- **Clipping.** A peak of 0.98 full scale or higher flags the whole channel. Restore recording headroom before comparing results. Changing the stimulus level can change how a nonlinear patch responds.
- **Extended bass.** `Options.Extended` checks 20–40 Hz with a −130 dBFS floor and a 20 dB silence margin. Both independent takes must meet the stability threshold and agree. Report extended and missing bins separately when comparing coverage.
- **Harmonics.** `HarmonicRatio` reports the root-sum-square of harmonics 2–10 relative to the fundamental. The raw ratio includes residual noise and harmonics in the input path. Individual readings identify harmonics that clear the recording floor.

`Curve.At` interpolates on a log-frequency axis and preserves gaps from rejected bins. Keep broadband and focused bass as separate traces for nonlinear patches. Strongly attenuated patches can have gaps even with the focused stimulus. Simultaneous tones can also share bins with intermodulation products.

In the November 2026 bench tests, the focused stimulus improved deep-bass coverage for quiet profiles. Concert Bass remained difficult to interpolate between measured gain and drive settings. The tested BGR UB Metal profile stayed below the standard floor. Match the original stimulus and capture setup when using those calibrations.

Use `Bilinear` to interpolate within a measured gain and drive cell. Use `Curve.Cascade` to combine the magnitude of serial blocks measured at appropriate operating levels. `Compare` reports coverage, median offset, and the ninety-fifth percentile of absolute and shape errors. It counts usable measured frequencies with usable predictions, including interpolated predictions. To require exact shared bins, use the same frequency grid or filter the measured curve to frequencies present in the prediction before calling `Compare`.

## Measure stereo phase

`Result.Stereo` gives the first channel's complex transfer divided by the second channel's transfer. Both channels must have a usable magnitude at that frequency. By default, the phase in every settled window must be within five degrees of the capture's circular mean. With `Repeat` enabled, the repeat must pass the same check, and the means must agree within five degrees. Use `Options.PhaseToleranceDegrees` to adjust the threshold.

Record a separate **THRU** reference close in time to the patch capture. Match the stimulus, playback on both channels, sample rate, routing, and recording gain. Use `measured.Stereo.Relative(thru.Stereo)` to correct fixed channel differences at exact shared bins. `CompareStereo` reports the ninety-fifth percentile of magnitude errors and shortest wrapped phase differences across usable shared frequencies.

A common timing shift cancels in the channel ratio. Use the complex ratio to evaluate how channels combine. Equal magnitudes can reinforce or cancel, depending on phase.
