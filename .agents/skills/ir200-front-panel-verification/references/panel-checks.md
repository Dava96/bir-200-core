# Repeat the IR-200 front-panel checks

- **Memory switches.** Read the selected memory and save the edit buffer. Ask the owner to press the switch assigned to Memory Up once and report the display. Read the selected memory again. Ask for one Memory Down press and confirm the original selection and edit buffer.
- **Auto Off.** Record the original option. Ask the owner to select OFF, 20 MIN, and 10 HOURS one at a time. After each confirmation, read the Auto Off byte in `SYSTEM%PREF` and record it beside the displayed label. Ask the owner to restore the original option and verify it.
- **USB mode.** Record the starting mode and MIDI/audio endpoints. Close the host session. Ask the owner to disconnect USB, change the mode on the panel, and reconnect. Wait for confirmation at each step. Re-enumerate the endpoints, reopen the music MIDI pair if available, and read the USB mode. Repeat the disconnect and reconnect sequence to restore the original mode. Verify its endpoints and readback.
