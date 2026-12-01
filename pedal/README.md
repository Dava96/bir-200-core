# Live editing an IR-200 patch

Use the IR-200's ordinary USB MIDI input and output. In VENDOR mode install the BOSS driver for the host OS. The application owns its MIDI driver. RtMidi uses WinMM on Windows and CoreMIDI on macOS and requires cgo when building the application. The core library itself imports only the Go port interfaces.

```go
driver, err := rtmididrv.New()
if err != nil {
    return err
}
defer driver.Close()

session, err := pedal.Connect(driver)
if err != nil {
    return err
}
defer session.Close()

memory, patch, err := session.ReadLive(ctx)
if err != nil {
    return err
}
gain, err := patch.Amp().Value(amp.Gain)
if err != nil {
    return err
}
err = session.EditLive(ctx, memory, func(current *bank.Patch) error {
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

Import the native driver from `gitlab.com/gomidi/midi/v2/drivers/rtmididrv`. For manual port selection, pass dedicated input and output ports to `pedal.Open`. Closing the session stops listening and closes the ports. Close the driver afterward.

`ReadLive` reads the temporary edit buffer including unsaved panel edits. `EditLive` reads the current buffer, invokes the callback, and verifies changed blocks over USB. It checks the expected memory before each write. Return an error from the callback to discard an edit. The callback runs while the session is locked and should only edit the supplied patch.

`ReadMemory(ctx, n)` reads stored memory 1–128 without recalling it. `SaveToMemory(ctx, n, patch)` replaces the known patch parameters in that destination. The patch may come from `ReadLive` or an opened backup's `Patch` method. A successful save verifies every stored block. Patch saves reference the pedal's existing IR slots. They do not transfer a bank's IR audio, system settings, or MIDI tables.

The IR-200 accepts writes block by block. An interrupted operation can leave some blocks updated. After a failed live edit, read the live state again before applying a relative change. A saved-memory write can be retried with the same patch; the session reads the destination again and writes the remaining differences. The pedal cannot lock its front panel during a transfer through this API, so keep the same memory selected during a live edit.

Windows hardware checks covered temporary edits and a direct stored patch-name write in memory 001 that survived a power cycle. The macOS MIDI backend still needs testing on a physical Mac.

## Import a WAV into a physical IR slot

Use an open pedal session to install one selected channel directly into a physical user slot:

```go
err := session.ImportWAV(ctx, 128, "my-cab.wav", wavBytes, 0)
```

The destination is 1–128. Channel 0 selects mono or stereo left, and 1 selects stereo right. This replaces the destination IR, including the sound used by any patch referencing that slot. After transfer, the session reads the display name, filename and all coefficient bytes back from the device. On cancellation, disconnection or a verification error, the slot may be partially updated. Reconnect and repeat the complete import to recover it. Use the patch cabinet selection separately to audition the slot.

## Swap two user IR slots

Call `session.SwapImpulseResponseSlots(ctx, first, second)` with slot numbers 1–128. It reads the two slot records, exchanges their names, filename records and coefficients, and verifies the writes. Swapping with an empty slot moves the IR. Patches and favorites keep their slot numbers.

The device receives multiple writes. After an interrupted swap, the session attempts to restore the original records. If recovery also fails, retain the returned error, reconnect the same pedal and restore the snapshots before making further changes to those slots:

```go
var recovery *pedal.ImpulseResponseSwapRecoveryError
if errors.As(err, &recovery) {
    return recovery.Restore(ctx, reconnectedSession)
}
```

Recovery snapshots live in the error object in application memory. Keep a backup if recovery must survive closing the application.

## Load a patch editor

Call `ReadEditor` with an optional progress callback to load the stored patch blocks, editor settings, and user IR names and filenames. The callback counts completed memories and IR slots. Use `ReadUserIR` to fetch coefficients for a single slot, or `ReadUserIRs` to fetch every slot for a portable patch import.

After writing selected stored patches, pass the previous and written patch tables to `RefreshSelectedMemory`. The session recalls the current slot through the configured MIDI program map when the live buffer matches the previous stored patch. The recall leaves unsaved front-panel edits in place and reports when MIDI reception or the program map prevents a refresh.

Call `WriteSettings` with the previous and updated system settings and MIDI program map to save settings independently of stored patches and IRs. The session checks the changed blocks against the previous and updated values before writing and verifies each written block.

## Back up the pedal

Call `file, err := session.ReadBackup(ctx)` on an open session. On success, `file.Encode()` returns the complete IR-200 `.alb` for saving to disk. The read includes all 128 stored memories, system settings and selected memory, MIDI program map, cabinet favorites, IR order and all 128 user IR slots. Empty slots encode as JSON `null`.

Keep the pedal settings and stored memories stable during the read. The pedal serves the backup in multiple requests. Unsaved edits in the current edit buffer are available separately through `ReadLive`. Cancellation or a failed read returns an error and no file.

## Restore a complete backup

Open the source file with `backup.Decode(data)`, then call `session.RestoreBackup(ctx, file)`. The operation checks the revision, block layout and IR payloads before writing. Use a complete revision 0000 IR-200 backup. The pedal must already use the USB mode recorded in the file. Change that mode on the panel with USB disconnected if the modes differ.

Restore compares the file with the pedal, writes differing user IR slots and stored patch or settings blocks, and applies selected memory last. It then reads every file-backed block again, including the names, filename padding and coefficients of populated slots. Success means the readback matched the file's decoded device bytes. A null IR slot restores as empty. The file contains no underlying sample data for an empty slot.

Save any unsaved edits you want to keep before restoring and leave the front panel alone during transfer. An interruption can leave a partial restore. Reconnect and retry with the same file to complete it. Keep a separate backup of the previous state if you want to return to it.
