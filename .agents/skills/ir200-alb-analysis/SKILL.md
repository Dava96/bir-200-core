---
name: ir200-alb-analysis
description: Inspect, compare, or explain BOSS IR-200 .alb backup files directly in bir-200-core. Use to identify JSON sections, interpret hexadecimal fields, trace patch or IR changes, or reconcile file evidence with the current codec.
---

# Inspect IR-200 ALB backups

Start with [the ALB format map](references/alb-format.md) for section names, patch offsets, and corrections to the early research. For a known field, verify its representation in the linked Go codec. Treat the file as evidence of stored data. A label, an accepted device range, and the audible effect of a setting may each need separate evidence.

## Trace a change

1. Keep the source files intact. Record the device, format revision, and how each export was produced. To isolate a field, use comparable exports from before and after one known change. A repeat export with no edit helps identify unrelated churn.
2. Read both files with `os.ReadFile` and load each with [backup.Decode](../../../backup/file.go). Record `Device`, `FormatRevision`, the lengths of `UserPatch` and `ImpulseResponseData`, and `UnknownSections()`. If an envelope fails to decode, report the error with its source filename.
3. Decode only with the representation supported at that offset. Keep the literal before/after values beside their decoded values. Check the inverse with a second change or an existing fixture. Report uncertainty for unknown bytes and leave them intact. Use the core APIs when editing a backup is part of the task.

## Compare with the Go codec

- **Patches.** Compare `File.UserPatch[memory-1]` by block key, then compare its encoded strings at each offset. Use `File.Patch(memory)` and the patch accessors to interpret changed fields. For example, compare `UserPatch[5][amp.Key]` for stored memory 6, then use `Patch(6)` and `patch.Amp().Value(amp.Gain)` to check the decoded gain.
- **Settings and tables.** Compare `System`, `MIDI`, `CabinetFavorites`, and `ImpulseResponseIndex` by block key and offset. Use their accessors to decode the values, such as `System.Value`, `MIDI.Destination`, and `ImpulseResponseIndex.Order`.
- **User IRs.** Compare `ImpulseResponseData[slot-1]` for each physical slot. Record whether each entry is nil. For populated slots, compare `Name`, `Filename`, and the bytes from `Coefficients` independently. Report a digest when the coefficient payload is large.

Report the zero-based record and byte offset alongside the displayed memory or slot number. Compare parsed values so whitespace and object-key order do not affect the result. If literal JSON is the evidence, such as a missing key versus an explicit `null` or the contents of an unknown section, check that part of the original bytes with Go's `encoding/json` and `json.RawMessage`.
