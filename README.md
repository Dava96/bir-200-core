# BIR-200 Core

Shared Go library for the [BIR-200 desktop editor](https://github.com/Dava96/bir-200) and future patch-sharing API.

Use the [pedal package](pedal/README.md) to read the current sound, audition patch edits over USB MIDI, and save a patch into memory 1–128.

## Backup editing

Use `backup.Decode` to open an IR Loader export. System and table setters update the file in place. To edit a patch, call `File.Patch(memory)`, edit the returned patch, and call `File.SetPatch(memory, patch)` before `File.Encode()`. The codec preserves unknown top-level sections, unknown patch blocks, empty IR slots, and existing encrypted coefficients. Encoding produces equivalent JSON and may change whitespace and object key order.

```go
file, err := backup.Decode(data)
if err != nil {
    return err
}
if err := file.System.Set(system.AutoOff, system.AutoOffTwentyMinutes); err != nil {
    return err
}
if err := file.MIDI.SetDestination(128, 127); err != nil {
    return err
}
encoded, err := file.Encode()
```

## Scope

- Read and write IR-200 .alb banks while preserving unmapped data.
- Organize parameter handling by domain, including amp, EQ, cabinet, noise suppressor, and send/return, with shared hexadecimal decoding.
- Import and export one or more patches.
- Reserve the IR domain for future WAV conversion and IR transfer. Preserve existing IR data during ordinary bank edits.
