# Patch response calibration

The estimator uses the IR-200 USB bench measurements at `research/amp-baseline-20261128`. The binary calibration asset contains derived curves and has no patch names or backup data. Rebuild it from the core repository root with Python 3 when the bench measurements are available locally.

```sh
python tools/build_response_calibration.py research/amp-baseline-20261128 response/estimate/calibration.json.gz
```

The amp estimate uses the 0.020 USB peak reference curves, interpolates between the measured Gain settings for each Gain mode and Solo state, and adds interpolated tone-control changes. Where available, it uses five tone positions and the measured pair and three-way corrections. The estimator uses measured Level and Solo Level offsets when available. The bundled data has no volume offsets, so it uses the fallback of 0.3 dB per step relative to 50. Cabinet traces use the dense factory magnitude and relative phase measurements. The preview approximates Mic Level and Direct Mix as linear wet and dry amplitudes. Combined paths add the amp and cabinet curves with the response package.

A gap indicates unavailable calibration. User IR slots have no factory measurements. The curves describe the amp and cabinet blocks under the reference stimulus. Patch EQ, ambience, the effects loop, and drive changes from the player's signal are outside this preview.
