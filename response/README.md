# Measure the current IR-200 response

Use this package to measure stereo magnitude, gain relative to a reference, or harmonic content at a chosen input drive. The package generates normalized audio and analyzes recordings. A host audio adapter supplies the playback and recording.

Use the [patch estimator](estimate/README.md) for an offline estimate from amp and cabinet settings.

## Capture the response

On Windows, use the optional [IR-200 USB audio connector](wasapi/README.md) to capture directly from the pedal.

On IR-200 USB, route playback to **DRY** and record **EFX** at 44.1 kHz. The adapter implements the [Transport](capture.go) interface. Duplicate the mono stimulus to both playback channels for the stereo routing used in the research. Play the period continuously for the requested frame count, using zeros for the silence request. Return normalized deinterleaved PCM with the same channel order, clock and gain for every request. Align frame zero with playback start. The settling interval must cover transport latency and the time for the patch to reach a steady output. Keep monitoring feedback out of the route. An adapter should report device errors and audio dropouts.

For a current patch, use the MIDI session's [MeasureLive](../pedal/response.go) method. It reads the selected memory and live edit buffer before and after the audio capture. It sends MIDI read requests and issues no patch writes or recalls. Keep the pedal controls, effects, audio routing and system settings fixed throughout capture. A front-panel or other host change that gets reversed during capture can escape the endpoint check.

The following example assumes an open MIDI session and a configured audio adapter.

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

Use Measure with an audio-only setup. For pre-recorded PCM, obtain one period with Stimulus.Waveform and the required frames per take with Stimulus.CaptureFrames. Pass the stimulus recording and a matched silence recording to Analyze. For extended deep-bass analysis, also supply an independent repeat and use the same options for frame planning and analysis. To compare two captures, keep the stimulus, route and host gain identical and subtract a measured reference with Curve.Relative. A THRU reference can remove the common capture path from the displayed magnitude. When testing a preset at more than one drive, capture each drive separately.

## Choose the playback signal

A Stimulus specifies the mono PCM to play and the FFT bins to measure.

| Stimulus | Coverage | Use |
| --- | --- | --- |
| Broadband | 103 excited frequencies from 26.9 Hz to 16 kHz | Baseline and tone-control comparisons |
| DenseBroadband | Dense amp grid from 21.5 Hz through the highest FFT bin below 20 kHz | Extended detail and calibration, with less energy at each tone for the same peak |
| FocusedBass | 30 excited frequencies from 20.19 to 39.70 Hz, with 0.673 Hz spacing | More energy per deep-bass tone and longer analysis windows |
| Sine or MeasureSines | One tone per capture at the closest FFT bin | Fundamental response and individual harmonics through H10 where below Nyquist |

Zero hertz on a graph is an axis boundary outside these measurements. Use Multisine to select custom coherent FFT bins or FromPCM to replay the original periodic waveform from an experiment. The presets reproduce the research grids and use deterministic Go-generated phases. Phase, per-tone energy and RMS matter for nonlinear patches. For direct repeat comparisons, import or preserve the exact waveform.

## Interpret the result

Each excited tone is evaluated independently for each channel. The default protocol takes the median level across three settled windows. The output must clear −105 dBFS and exceed the matched silence bin by at least 15 dB. The output window spread and, when requested, independent repeat difference must stay at or below 0.75 dB. Peak at or above 0.98 full scale flags the entire affected channel. For an overloaded capture, regain recording headroom before comparing results. Changing stimulus drive can change the sound of a nonlinear patch.

Options.Extended restates the 20–40 Hz measurement gate at −130 dBFS and a 20 dB silence margin for both independent takes. Each take must meet the stability threshold, and the takes must agree. An extended reading is marked on the result. A caller should report missing and extended bins separately when comparing coverage. HarmonicRatio reports the raw root-sum-square H2–H10 over the fundamental. Individual harmonic readings identify contributions that clear the recording floor. The raw ratio includes residual noise and any harmonics already present in the input path.

Use Curve.At for dB interpolation on the log-frequency axis. It preserves gaps from rejected bins and omits frequencies beyond the measured band. Keep broadband and focused bass as distinct driven traces where a patch is nonlinear. For a calibrated preview, Bilinear estimates within a measured gain and drive cell. Choose axes appropriate for the calibration, such as knob position and logarithmic input drive. Cascade combines serial block magnitudes measured at appropriate operating levels.

Compare reports coverage, median offset, 95th-percentile absolute error and 95th-percentile shape error against independent captures. The minimum bin count includes each usable measured frequency with a usable prediction, including interpolated predictions. To enforce a minimum of 10 exact shared bins in the focused 20–40 Hz band, use curves on the same frequency grid or filter the measured curve to frequencies present in the prediction before comparing.

In the November 2026 IR-200 bench experiments, the focused multisine improved 20–40 Hz coverage under the tested quiet profiles. A Concert Bass profile remained difficult to interpolate between gain and drive anchors, while the tested BGR UB Metal profile stayed below the standard floor. Preserve the stimulus and capture protocol when applying a calibration. Interpolation errors can be larger at unmeasured settings, and strongly attenuated profiles can have no usable response in the deep-bass band. The curves capture steady-state magnitude under the supplied signal. Simultaneous tones may share bins with intermodulation products on a distorted patch.

## Measure stereo phase

With two recorded channels, Result.Stereo reports the complex transfer of the first channel A divided by the second channel B at each excited frequency. A stereo point requires usable magnitude readings on both channels. The phase of every settled window must be within five degrees of that capture's circular mean. With Repeat enabled, the repeat windows must pass the same check, and the two means must agree within five degrees. Adjust this check with Options.PhaseToleranceDegrees. Use a repeat to assess run-to-run phase stability.

Record a separate THRU reference with the same stimulus, playback on both channels, sample rate, routing and recording gain. Keep it close in time to the patch capture. Call measured.Stereo.Relative(thru.Stereo) to divide the complex A/B response by the reference A/B response at exactly matching bins. The division corrects fixed differences between the two channels. CompareStereo reports the 95th-percentile magnitude error and shortest wrapped phase difference across shared usable frequencies.

The phase is relative between simultaneously recorded channels on the measured route. A common timing shift between captures cancels in the A/B ratio. A coherent mix requires complex channel ratios because signals of equal magnitude can reinforce or cancel depending on their phase. The magnitude curves alone give no phase information for such a blend.
