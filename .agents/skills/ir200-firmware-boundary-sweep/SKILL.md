---
name: ir200-firmware-boundary-sweep
description: Repeat automated MIDI parameter boundary probes or USB audio sweeps on the BOSS IR-200. Use to check for changes after a firmware update or to verify a suspected boundary change.
---

# IR-200 firmware boundary sweep

1. Record the firmware version, USB mode, host driver, routing, and the baseline to compare against. Keep the input signal, loaded IR, and settings the same across runs.
2. Save the selected memory, live edit buffer, and original bytes of every block the test can change. Use an inactive scratch memory for stored-value probes and the edit buffer for audio sweeps.
3. Run the relevant steps in the [sweep protocol](references/sweep-protocol.md). Read back each write. If the selected memory changes unexpectedly, stop writing to the edit buffer until the selection is confirmed.
4. Restore the starting state and verify it by readback. Report differences in stored values and in measured response, along with the tested route and any unmeasured cases.
