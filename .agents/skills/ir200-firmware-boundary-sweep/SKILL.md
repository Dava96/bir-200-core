---
name: ir200-firmware-boundary-sweep
description: Plan or run an automated BOSS IR-200 firmware comparison for bir-200-core. Use to recheck accepted parameter ranges, stored MIDI values, or measured audio response after a firmware update or suspected change in pedal behavior.
---

# IR-200 firmware boundary sweep

Read the [recorded sweep protocol](references/sweep-protocol.md) for the original probe order, stimulus, comparison thresholds, and evidence files. Choose the smallest set of probes that can answer the question. Use the [front-panel verification skill](../ir200-front-panel-verification/SKILL.md) for a physical button, display label, or USB mode change. Use [IR audio testing](../ir-audio-testing/SKILL.md) to compare conversions of the same WAV.

## Set up the comparison

- Record the firmware version independently of the ALB format revision, which describes the backup format. Keep a baseline from the previous firmware when possible. Match the host driver, USB mode, route, sample rate, stimulus, loaded IR, and other settings. Without a matched baseline, report the results as a characterization of the tested unit.
- Before sending writes, record the selected memory, the live edit buffer, and the original bytes of every block the test can change. Use a designated scratch memory for stored-range probes and the temporary edit buffer for audio probes. Record the snapshots on disk so they survive a disconnect. See [the core's pedal workflows](../../../pedal/README.md).

## Measure and compare

1. **Storage boundaries.** Test declared endpoints and neighboring in-range values. Where a candidate just outside the range has a valid wire encoding, try it from both endpoints and read back the result. Record the sent bytes and the reply separately. A typed setter can check the application's validation; firmware behavior requires an actual device probe that reaches the pedal.
2. **Audio response.** Hold the other controls fixed and exercise the setting in a route where it can take effect. Compare minimum, midpoint, and maximum for continuous controls, or each choice for a small enumeration. Repeat the starting value to estimate capture variability. Read back each setting before capture. Repeat clipped and marginal results with the lower-drive or continuous-stream profiles in the protocol.
3. **Restore and report.** Restore the original bytes and verify them by readback. If the selected memory changed unexpectedly, stop writing to the edit buffer until the owner confirms or restores the selection. Report storage changes, measured audio changes, and coverage gaps separately. Include the route and the evidence behind any claim of a firmware change.
