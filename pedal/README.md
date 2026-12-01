# Work with an IR-200 over USB MIDI

Use the `pedal` package to read and edit a connected IR-200, manage its user impulse responses (IRs), or back up and restore the device.

## Connect to a pedal

1. Connect the pedal over USB. In **VENDOR** USB mode, install the BOSS driver for your operating system.
2. Open a MIDI driver and pass it to `pedal.Connect`. To select ports yourself, pass dedicated input and output ports to `pedal.Open`.
3. Close the session before closing the driver. The session stops listening and closes its ports.

Your app supplies the driver. For example, import `gitlab.com/gomidi/midi/v2/drivers/rtmididrv` to use RtMidi. Enable `cgo` and install a C and C++ toolchain to build with RtMidi. It uses WinMM on Windows and CoreMIDI on macOS. Hardware verification used Windows. The macOS backend still needs verification with a physical pedal.

## Audition a patch and save it to memory

`ReadLive` returns the selected memory and its edit buffer, including unsaved front-panel changes. `EditLive` updates and verifies changed blocks in that buffer. Keep the same memory selected throughout the edit. The session holds its lock while the callback runs. Edit only the supplied patch and return an error to cancel before any writes.

The following example increments the live gain by one step, then saves the edited patch to the original memory. It assumes an open session and imports the core `amp` and `bank` packages.

```go
memory, _, err := session.ReadLive(ctx)
if err != nil {
    return err
}
err = session.EditLive(ctx, memory, func(current *bank.Patch) error {
    gain, err := current.Amp().Value(amp.Gain)
    if err != nil {
        return err
    }
    return current.Amp().Set(amp.Gain, min(gain+1, amp.MaxGain))
})
if err != nil {
    return err
}
selected, edited, err := session.ReadLive(ctx)
if err != nil {
    return err
}
if selected != memory {
    return fmt.Errorf("selected memory changed to %d", selected)
}
return session.SaveToMemory(ctx, memory, edited)
```

Use `ReadMemory(ctx, n)` to read any stored patch in memories 1–128 without recalling it. `SaveToMemory` writes the known patch parameters and verifies the stored blocks. It uses the IRs already in the pedal's referenced slots. Transfer user IR audio, system settings, and MIDI tables separately.

An interrupted write can leave some blocks updated. After a failed live edit, read the buffer again before repeating a relative change. To retry a stored-memory write, pass the same patch to `SaveToMemory`. The session reads the destination again and writes the remaining differences.

## Load a patch editor

- Use `ReadEditor` to load stored patch blocks, editor settings, and user IR names and filenames. The optional progress callback counts completed memories and IR slots.
- Use `ReadUserIR` to read the coefficients for one slot. Use `ReadUserIRs` when a portable patch import needs every slot.
- After writing stored patches, pass the previous and written patch tables to `RefreshSelectedMemory`. It recalls the selected slot through the MIDI program map when the live buffer matches the previous stored patch. It preserves unsaved panel edits and reports when MIDI reception or the program map prevents recall.
- To update system settings and the MIDI program map independently of patches and IRs, pass the previous and updated snapshots to `WriteSettings`. The session checks for conflicts before writing and verifies each changed block it writes.

## Import a WAV into a physical IR slot

Use `ImportWAV` with a slot number in 1–128. Pass channel `0` for mono or stereo left. Pass `1` for stereo right. The import replaces the slot and changes the sound for any patch that references it.

```go
err := session.ImportWAV(ctx, 128, "my-cab.wav", wavBytes, 0)
```

The session verifies the display name, filename, and coefficients after the transfer. An interrupted or failed transfer can leave the slot partially updated. Reconnect if necessary and repeat the full import. To audition the imported IR, select its slot in the patch's cabinet settings.

## Swap two user IR slots

Call `SwapImpulseResponseSlots(ctx, first, second)` with two slot numbers in 1–128. An empty slot works as a destination when moving an IR. Patches and cabinet favorites keep their slot numbers.

If the swap fails after writing begins, the session attempts to restore the original slots. If that also fails, keep the error and reconnect the same pedal. Restore the snapshots before changing either slot again.

```go
var recovery *pedal.ImpulseResponseSwapRecoveryError
if errors.As(err, &recovery) {
    return recovery.Restore(ctx, reconnectedSession)
}
```

The error holds the recovery snapshots in memory. Keep a separate backup if you need those records after closing the app.

## Back up the pedal

Call `ReadBackup(ctx)`, then use `file.Encode()` to serialize the result to an `.alb` file. The backup contains all 128 stored memories, system settings, the selected memory, the MIDI program map, cabinet favorites, IR order, and all 128 user IR slots. Empty slots encode as JSON `null`.

Keep the pedal settings and stored memories stable during the read. Use `ReadLive` to access unsaved buffer edits separately. If the read fails or you cancel it, `ReadBackup` returns an error and no file.

## Restore a complete backup

1. Save any unsaved edits you want to keep and back up the current pedal state if you might need it later.
2. Open a complete revision `0000` IR-200 file with `backup.Decode(data)`.
3. Confirm that the pedal uses the USB mode recorded in the file. To change modes, disconnect USB and use the front panel.
4. Call `RestoreBackup(ctx, file)` and leave the pedal controls alone until verification finishes.

The session validates the file before writing. It writes differences, applies the selected memory last, and verifies every file-backed block and user IR slot. A JSON `null` IR slot clears the destination. An interruption can leave a partial restore. Reconnect and retry with the same backup.
