# Recorded IR-200 front-panel checks

These checks were documented in the 27 November 2026 hardware notes. The owner operated the panel and the host recorded the USB evidence. Start from the current pedal state when repeating any of the examples.

| Check | Guided action and evidence |
|---|---|
| Onboard memory switches | Start from a known memory. Ask the owner to actuate the switch assigned to step up and report the displayed memory. Verify the new selection, then ask for the reverse action and verify the restored selection and edit buffer. The owner observed 6 → 7 → 6. The final USB readback confirmed memory 6. |
| Auto Off labels | Ask the owner to select one displayed option, confirm its label, and then read the corresponding system field. On the recorded unit, OFF read back as raw `00` and 20 MIN as `02`. With the three menu options confirmed, 10 HOURS was mapped to `01` by elimination in the report. A fresh check can select and read all three explicitly. This maps labels to stored values. Measuring actual shutdown requires a separate elapsed-time check. |
| USB mode | Record the initial panel mode and host endpoints. The owner disconnected USB, selected GENERIC on the panel, and reconnected. Windows enumerated PID `0276`, raw mode `01`, and the ordinary music MIDI pair. No DAW CTRL pair or IR-200 WASAPI endpoint was observed in that mode. The owner returned to VENDOR, which had PID `0275`, raw mode `00`, and the DRY/EFX audio route. Recheck these observations after any firmware or driver change before using them as assumptions. |

For a new case, record the firmware, the starting selection and setting, the exact requested action, the owner's report, the expected and actual readback, and the restoration result. For example, a useful prompt is “Press the switch assigned to Memory Up once and tell me which memory the display shows.” Wait for the response before reading or issuing the next prompt.

A USB readback can verify the stored result. It does not establish pedal travel, the audible behavior of a physical controller, or an analog output route unless the relevant equipment and observations are included.

## Historical artifacts

The original operator checkout stored `whole-device-results-20261127.md`, `system-device-scope.md`, `onboard-switches-20261127.json`, and `usb-generic-panel-20261127.json` under its ignored `research/` directory. The table above captures the relevant observations without requiring those files in a new checkout.
