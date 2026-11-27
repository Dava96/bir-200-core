---
name: ir-audio-testing
description: Test changes in bir-200-core that could alter the sound or timing of an imported IR-200 impulse response. Use for WAV conversion, onset detection, resampling, normalization, tap or tail modeling, and coefficient encoding or transfer.
---

# Test impulse response audio

Run `go test ./ir/... -count=1` from the repository root. [TestConversionToneResponse](../../../ir/wav/response_test.go) uses a synthetic 96 kHz WAV with known taps. It compares the reference and converted tap responses at every integer frequency from 1 Hz through 20 kHz, including phase and onset delay. Use the existing resampling, normalization, tail, and coefficient tests to isolate changes. Add a focused fixture when the affected path has no representative case.

When assessing an audible change, compare the same WAV and channel with a known-good conversion from the base revision or the BOSS IR Loader. Include the sample rates and channels affected by the change. Explain any intended differences before updating expectations. Keep the source, baseline, settings, and tolerance fixed across the comparison.

## Compare on the pedal

Use a hardware A/B comparison when validating playback, particularly for changes to the modeled tail or device transfer. Store the reference and candidate in separate user IR slots and verify their records. Snapshot the slots, selected memory, temporary patch, and any system settings that the test changes. Restore and verify the original state afterward, including after an error.

- Feed identical input to both paths. Use THRU for the amp, matching cabinet levels, and bypass EQ and effects that would alter the comparison.
- Play a 1 Hz to 20 kHz sweep and, when measuring individual frequencies, a periodic broadband multisine. Capture both cabinet outputs simultaneously on the same clock. Swap the A/B slots and repeat. A cabinet THRU capture is a control for the ability to detect a difference.
- Check clipping, sample residuals, and frequency response. Report the maximum sample error, worst frequency or band, and whether gain, timing, or polarity changed. Exact PCM equality applies to the particular capture and resolution.

When hardware is unavailable, report the software result and its scope. The short synthetic fixture checks the decoded stored taps. The physical playback comparison covers the full response, including the tail.
