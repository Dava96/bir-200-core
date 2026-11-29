# Patch response calibration

The bundled calibration was derived from USB bench captures on one BOSS IR-200 on 28 November 2026. The bench used the Windows VENDOR USB driver version 1.0.0. The pedal firmware version was unverified.

## Rebuild the calibration

The committed gzip asset lets a clean checkout build and test the estimator. Rebuilding that asset requires the original processed bench exports, which are outside this repository. The generator packages those exports and has no hardware capture step.

From the repository root, pass the directory containing the exports to the Go command.

```sh
go run ./tools/build-response-calibration /path/to/bench-exports response/estimate/calibration.json.gz
```

| Path relative to the input directory | Contents |
| --- | --- |
| `frequency-response.csv`, `capture-summary.csv` | Amp gain grid, Solo references, Level and Solo Level sweeps, and peak checks |
| `gain-60-middle/frequency-response.csv`, `gain-60-middle/capture-summary.csv` | Additional sweeps and references at Gain 60 MIDDLE |
| `tone-controls-by-gain-and-solo/manifest.json`, `tone-controls-by-gain-and-solo/tone-response.csv` | Device-ordered `models` array and single-knob frequency responses |
| `tone-preview-validation/measured-and-predicted.csv` | Measured single-knob offsets at 25 and 75 |
| `tone-interaction-corrections/calibration-corrections.csv` | Measured pair and three-way residuals |
| `dense-response-retest/dense-factory-cabinet-responses.csv` | Factory cabinet magnitudes and relative phases on a shared frequency grid |

The bundled asset contains 103 amp frequencies, 237 amp anchors, 266 volume anchors, and 155 factory cabinet traces on a reduced grid of 355 frequencies.

## Repeat the bench measurements

Use the [response measurement API](../README.md) and its [Windows USB audio adapter](../wasapi/README.md). Repeating the experiment produces fresh measurements. Rebuilding the same asset requires the original exports.

- **Amp baseline.** Route identical signals to both USB DRY channels and capture stereo EFX at 44.1 kHz. Put both cabinets and ambience in THRU and disable patch EQ, send/return, and noise suppression. Use the 103-tone, 8,192-sample broadband grid at 0.020 full-scale peak. Record THRU and every amp at Gain 0, 20, 60, 90, and 120 in LOW, MIDDLE, and HIGH. Reference settings use Level, Solo Level, Bass, Middle, and Treble at 50. Measure silence and repeat reference captures.
- **Levels.** Sweep Level and Solo Level independently at 0, 25, 75, and 100 for Gain 20 LOW, 60 MIDDLE, and 120 HIGH. Keep Solo off for the Level sweeps and on for the Solo Level sweeps. Use the corresponding level-50 gain grid or Solo capture as the reference. Keep the other level control at 50. Reject captures with peaks at or above 0.98 full scale. The generator takes the median of the qualified differences from 100 Hz to 4 kHz.
- **Tone controls.** At Gain 20, 60, and 120, measure each knob at 0, 50, and 100 across all modes and both Solo states. Keep the other knobs at 50 and repeat the all-50 midpoint for each context. Measure the single-knob positions 25 and 75 in the follow-up contexts at 20 LOW, 60 MIDDLE with both Solo states, and 120 HIGH with Solo on. For pair and three-way correction captures, use the 0 and 100 corners. Subtract the single-knob deltas for each pair residual, then subtract the single and pair terms for each three-way residual. Record amp Level when reducing it for headroom.
- **Factory cabinets.** With the amp at THRU and cabinet adjustment at 0, set A to the factory selection and B to THRU. Use Mic Level 100 and Direct Mix 0 for the active cabinet. Capture at 0.105 full-scale peak on the dense 8,192-sample grid with bins from about 5.38 Hz through 20 kHz. Divide the complex A/B response by the interpolated A/B reference with both cabinets at THRU. Export dB magnitude and relative phase in degrees for all 155 selections. Leave unusable bins blank.

When repeating the bench, record the stimulus PCM, firmware, USB settings, and capture procedure with the exports. The committed measurement APIs can generate signals on the same grids. Input phase and per-tone drive can affect a nonlinear amp response.

## Interpret the estimate

The estimator interpolates measured amp gain and tone changes and adds Level and Solo Level offsets. Profiles with fewer than two measured levels use 0.3 dB per step relative to 50. The cabinet model approximates Mic Level and Direct Mix as linear wet and dry amplitudes. Combined paths add the amp and cabinet magnitudes in dB.

A gap indicates unavailable calibration. User IR slots have no factory measurements. Patch EQ, ambience, the effects loop, and drive changes from the player's signal are outside the estimate.
