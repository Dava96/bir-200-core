# Estimate the IR-200 amp and cabinet response

Call `estimate.Patch` with the amp and cabinet blocks to preview their magnitude response without a connected pedal. Pass `nil` for a block you don't need. The result includes the amp curve, both cabinet curves, and the two combined paths when their inputs are available.

```go
preview, err := estimate.Patch(patch.Amp(), patch.Cabinet())
if err != nil {
    return err
}
```

A nil curve means that the estimate is unavailable. Gaps mark frequencies without usable calibration. The model covers factory cabinets and approximates Mic Level and Direct Mix as linear wet and dry amplitudes. It adds amp and cabinet magnitudes in decibels for each combined path. For amp profiles with fewer than two measured levels, it uses 0.3 dB per step relative to 50.

The estimate covers the amp and factory cabinet under the reference stimulus. Measure the pedal for user IRs, patch EQ, ambience, the effects loop, or changes in drive from the player's input. [Response measurement guide](../README.md)

## Rebuild the calibration

The repository includes the calibration asset needed to build and test the estimator. To regenerate it, obtain the original processed bench exports separately. The generator reads those exports without capturing audio.

From the repository root, pass the export directory to the generator.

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

The bundled asset contains 103 amp frequencies, 237 amp anchors, 266 volume anchors, and 155 factory cabinet traces on a reduced grid of 355 frequencies. The original bench used one BOSS IR-200 on November 28, 2026, with the Windows VENDOR USB driver version 1.0.0. The bench didn't verify the pedal firmware version.

## Repeat the bench measurements

Use the Windows adapter and the measurement API. Keep the exact playback samples, firmware version, USB settings, and capture procedure with the exports. Phase and per-tone levels can affect nonlinear responses. [Windows USB audio adapter](../wasapi/README.md) · [Measurement API](../README.md)

### Amp baseline

1. Route identical signals to both USB **DRY** channels and capture stereo **EFX** at 44.1 kHz.
2. Set both cabinets and ambience to **THRU**. Turn off patch EQ, the effects loop, and noise suppression.
3. Play the 103-tone, 8,192-sample broadband waveform at a peak of 0.020 full scale.
4. Record **THRU** and every amp at Gain 0, 20, 60, 90, and 120 in each gain mode. Set Level, Solo Level, Bass, Middle, and Treble to 50 for the reference. Measure silence and repeat reference captures.

### Level and tone sweeps

- **Level sweeps.** Measure Level and Solo Level separately at 0, 25, 75, and 100 for Gain 20 **LOW**, 60 **MIDDLE**, and 120 **HIGH**. Keep Solo off for Level and on for Solo Level. Keep the other level control at 50 and use the matching level-50 capture as the reference. Reject peaks of 0.98 full scale or higher. The generator takes the median qualified difference across 100 Hz–4 kHz.
- **Single knobs.** At Gain 20, 60, and 120, measure each tone knob at 0, 50, and 100 across all gain modes and both Solo states. Keep the other knobs at 50 and repeat the all-50 midpoint for each context. Measure 25 and 75 at Gain 20 **LOW**, Gain 60 **MIDDLE** with both Solo states, and Gain 120 **HIGH** with Solo on.
- **Interactions.** Use the 0 and 100 corners for pair and three-way captures. Subtract the single-knob deltas from each pair. Subtract the single-knob and pair terms from each three-way capture. Record amp Level if you lower it to gain headroom.

### Factory cabinets

1. Set the amp to **THRU** and cabinet adjustment to 0. Set cabinet A to the factory selection and cabinet B to **THRU**. Set Mic Level to 100 and Direct Mix to 0 on the active cabinet.
2. Capture at 0.105 full-scale peak on the dense 8,192-sample grid with bins from about 5.38 Hz through 20 kHz.
3. Divide the complex A/B response by the interpolated A/B reference with both cabinets at **THRU**.
4. Export magnitude in decibels and relative phase in degrees for all 155 selections. Leave unusable bins blank.
