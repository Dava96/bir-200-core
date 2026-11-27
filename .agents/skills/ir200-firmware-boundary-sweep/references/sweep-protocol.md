# Repeat the IR-200 boundary sweep

## MIDI storage

1. Seed the scratch field at its minimum. Write each endpoint, one inside each endpoint, and any relevant encoding transition such as 15/16 or 127/128. Enumerate small sets of choices.
2. For each adjacent out-of-range value with a valid wire encoding, seed the minimum, send the candidate, and read back. Repeat from the maximum to distinguish rejection from clamping. Send the probe at the device layer so application validation does not intercept it.
3. Log the block, offset, displayed value, seed, bytes sent, and bytes returned. Mark whether the reply retained the seed, accepted the candidate, returned a different value, or was missing. Restore the field before moving on.

## USB audio

1. Use stereo Windows WASAPI at 44.1 kHz in VENDOR mode. Play USB DRY and capture EFX for most controls. Use MIX playback for MIX or loopback controls, and DRY capture for dry output. Hold routing, levels, and other controls fixed. Enable the feature being measured, such as a nonzero EQ band gain when testing frequency or Q.
2. Create one 8,192-frame period using these nominal frequencies in Hz, rounded to FFT bins: 20, 25, 31.5, 40, 50, 63, 80, 100, 125, 160, 200, 250, 315, 400, 500, 630, 800, 1,000, 1,250, 1,600, 2,000, 2,500, 3,150, 4,000, 5,000, 6,300, 8,000, 10,000, 12,500, 16,000. Use phase seed 200 with NumPy's default generator or replay the saved stimulus. Scale the peak to 0.042 full scale. If any capture reaches 0.99, repeat that field at 0.00525.
3. Capture minimum, midpoint, maximum, then minimum again. For small enums, capture each value and repeat the first. Play four periods and measure the third for tone level and interchannel phase. For gate tests append three periods with a falling envelope. For ambience stop the signal and capture the decay. Measure decay in 10 ms RMS windows.
4. Flag a difference when tone level changes by more than `max(1 dB, 2 × repeat error + 0.5 dB)`, envelope level by more than `max(3 dB, 2 × repeat error + 1 dB)`, or interchannel phase by more than `max(15°, 2 × repeat error + 5°)`. Floor tone and envelope measurements at −90 dBFS. Use phase bins above −65 dBFS on both channels.
5. For marginal results, keep the stream open and alternate min, max, min, max. Let the signal settle and take the median of three complete periods per setting. Require both pairs to move in the same direction by more than 1 dB plus twice the worst within-setting repeat difference in that bin and channel.
