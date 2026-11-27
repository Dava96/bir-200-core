# Recorded IR-200 sweep protocol

The 27 November 2026 work included a USB MIDI boundary sweep and a USB audio response sweep on Windows. The archived notes identify the unit, routes, and raw observations but do not record the firmware version. Use a freshly recorded firmware version when collecting comparable results on either side of an update.

## MIDI storage pass

The patch pass addressed inactive scratch memory 128 with memory 6 selected. It exercised all 108 numeric fields across 16 parameter blocks and all 16 patch-name bytes. Most numeric probes included both endpoints, their in-range neighbors, and the first representable value outside the range. The pass also checked multi-nibble transitions where relevant, such as 15/16 and 127/128. Small enums were enumerated. Record application values, raw encoding and bias, and replies separately.

For the follow-up, seed each endpoint before writing the same out-of-range candidate. Classify the reply as the sent value, the seeded value, a different value, or no valid reply. An unchanged reply from one anchor can also be consistent with clamping to that anchor. All 216 adjacent out-of-range patch probes in the recorded run returned their seeded values. This observation describes those inputs on that unit. The separate system pass found that Auto Off accepted an extra value beyond the loader range used at the time.

Log one row per probe with memory, block, field, offset, display value, anchor, before bytes, sent bytes, readback, and outcome. Keep the original state available for restoration before performing any probe that writes to the device.

## USB audio pass

| Setting | Recorded profile |
|---|---|
| Host and route | Windows WASAPI, VENDOR mode, 44.1 kHz stereo. USB DRY playback to EFX capture for most fields. Use MIX playback for loopback or MIX input and DRY capture for dry-out controls when recreating those cases. |
| Stimulus | 30 nominal frequencies from 20 Hz to 16 kHz in one 8,192-sample period, rounded to the nearest FFT bins. Save the actual stimulus samples or its exact construction. The historical script used NumPy's default generator with seed 200 and one uniform phase per bin. |
| Nominal frequencies in Hz | 20, 25, 31.5, 40, 50, 63, 80, 100, 125, 160, 200, 250, 315, 400, 500, 630, 800, 1,000, 1,250, 1,600, 2,000, 2,500, 3,150, 4,000, 5,000, 6,300, 8,000, 10,000, 12,500, 16,000. |
| Drive | Peak 0.042 full scale, with affected fields recaptured at 0.00525 when output peaks reached 0.99. Compare like drive levels. |
| Capture | Four steady periods. Analyze the third period per channel for tone levels and interchannel phase. For gate checks, follow with three periods under a falling envelope. For ambience, stop the stimulus and capture the decay. Record 10 ms stereo RMS for time-dependent effects. |
| Parameter order | For larger ranges use minimum, midpoint, maximum, then repeat the minimum. Test all choices in small enums and choose explicit cabinet positions at the relevant boundaries. Enable the feature that makes the setting observable, such as a band with nonzero gain for an EQ frequency or Q check. |

The recorded screening criteria required a tone delta greater than `max(1 dB, 2 × repeat error + 0.5 dB)`, an envelope delta greater than `max(3 dB, 2 × repeat error + 1 dB)`, or an interchannel phase delta greater than `max(15°, 2 × repeat error + 5°)`. Spectral and envelope measurements used a −90 dBFS floor. Phase used bins above −65 dBFS on both channels. These were screening criteria for a measurable difference. Use repeated captures and a matched route to attribute a change to firmware.

For marginal controls, the historical follow-up kept the DRY-to-EFX stream open and alternated minimum, maximum, minimum, maximum. After allowing the pipeline to settle, it used the median magnitude from three complete periods. Both pairs had to move in the same direction, by more than 1 dB plus twice the worst difference between repeats of either setting in the same bin and channel.

The primary pass collected 648 captures across 148 fields, with 32 lower-drive repeats. The results covered the selected USB routes. Analog output voicing, headphones, a connected effects loop, DIN MIDI, and physical controller travel need their own fixtures.

## Historical artifacts

The original operator checkout kept the research under the ignored `research/` directory. These files can help if that archive is available. The procedure above travels with the skill.

- `patch-boundary-results-20261127.md`, `patch-field-probes-20261127.csv`, and `patch-outside-anchored-20261127.csv` contain the patch summary and raw probes.
- `audio-sweep-20261127-112141/` holds the primary `manifest.json`, `measurements.jsonl`, `parameter-results-final.csv`, `coverage.csv`, `continuous-confirmation.csv`, and restoration evidence.
- `run_audio_sweep.py`, `run_audio_headroom.py`, `run_audio_continuous.py`, and `analyze_audio_sweep.py` were the historical Windows harness. The acquisition scripts assume the local BOSS Loader installation, named MIDI and WASAPI endpoints, and local backup files. Inspect and adapt those assumptions before reusing them on a later setup.
