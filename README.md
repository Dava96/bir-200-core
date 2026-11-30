# BIR-200 Core

Shared Go library for the [BIR-200 desktop editor](https://github.com/Dava96/bir-200) and future patch-sharing API.

Use the [pedal package](pedal/README.md) to audition live edits, save patches and back up or restore a complete IR-200 over USB MIDI.

Use the [response package](response/README.md) to measure the current audio path with a host audio adapter, qualify stereo response bins and validate a calibrated magnitude preview.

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

Use `file.ReplaceFile(path, data, recovery)` to save over an existing backup. Pass the exact bytes read from the destination as `data`. To preserve a recovery copy, pass a `backup.RecoveryCopy` with an existing directory and a file name pattern such as `bank-recovery-*.alb`. On success, use the returned `Contents` as the expected bytes for the next save. If a later step fails after the recovery copy is created, the result still includes its path.

## User IR import

`File.ImportWAV(slot, filename, wavBytes, channel)` converts a WAV and replaces the selected user IR in the in-memory backup. Slots run from 1 to 128. Use channel 0 for mono or stereo left and 1 for stereo right. To keep both sides, import them into two slots. Call `File.Encode()` to serialize the result.

```go
if err := file.ImportWAV(1, "my-cabinet.wav", wavBytes, 0); err != nil {
    return err
}
encoded, err := file.Encode()
```

The importer accepts mono and stereo RIFF/WAVE at 44.1, 48 and 96 kHz with 8-, 16-, 24- or 32-bit integer PCM, or 32-bit IEEE float samples. The first channel determines the onset for both channels. Up to 500 ms after that onset contributes to the cabinet model. A silent file or a clip too short to measure the normalization band returns an error. The display name uses up to 16 characters of the filename stem, with non-ASCII characters replaced by `?`. Stereo selections add `[L]` or `[R]`. The original filename field holds up to 127 UTF-8 bytes on import.

With `github.com/Dava96/bir-200-core/ir` imported as `ImpulseResponse`, `ImpulseResponse.ConvertWAV` returns the native little-endian coefficient words for one channel. `Slot.Coefficients()` returns the same representation from an existing encrypted backup entry.

Use `file.SwapImpulseResponseSlots(first, second)` to exchange two complete user IR entries in the backup, then call `file.Encode()`. An empty slot can be either endpoint. Patches and cabinet favorites continue to reference their existing slot numbers.

## Scope

- Read and write IR-200 .alb banks while preserving unmapped data.
- Organize parameter handling by domain, including amp, EQ, cabinet, noise suppressor, and send/return, with shared hexadecimal decoding.
- Import and export one or more patches.
- Convert a WAV channel into user IR coefficients and encode them into an IR slot. Ordinary bank edits preserve existing encrypted IR data.

## Go documentation style

Document new public APIs with a doc comment immediately above the declaration. Open with a complete sentence that names the declaration and states what it does. Start package summaries with `Package name`. A type can start with an article, as in “A File …”. Keep the first sentence useful on its own because Go uses it as the synopsis. See the [Go doc comment guide](https://go.dev/doc/comment) and [the backup package](backup/file.go).

Read the implementation and tests first. Explain the behavior that changes how callers use the API. For a backup edit, that includes when the change becomes part of the file. For a pedal write, it includes what can have changed after an error and how to retry. Put shared rules on the package or type and link to them from related methods. Use a worked example for calls that need to happen in sequence. See [the backup editing example](backup/file.go) and [the pedal recovery comments](pedal/patch.go).

Use blank comment lines between paragraphs and on either side of a `# Heading`. Indent code examples. Use `[File.Encode]` for a Go symbol and `[format guide]: URL` to define an external link on a separate line. Start a deprecation paragraph with `Deprecated: ` and explain the reason or give the replacement when one exists. See [io/fs](https://pkg.go.dev/io/fs#hdr-Path_Names) for package sections and [crypto/rc4](https://pkg.go.dev/crypto/rc4#Cipher.Reset) for a deprecation notice.

Go CI runs the documentation checks on pull requests and pushes to main. To run them locally, install [Vale 3.29.0](https://github.com/vale-cli/vale/releases/tag/v3.29.0) and run these commands from the repository root.

```console
vale --no-global sync
vale --no-global .
vale --no-global test --coverage .vale/styles/GoDoc
golangci-lint run ./...
```

[Vale’s GoDoc rules](.vale/styles/GoDoc) check package-synopsis punctuation, heading markers and spacing for capitalized headings, fenced code blocks, inline Markdown links to URLs, deprecation paragraphs, and tags such as `@param`. These formatting checks are errors. Vale also warns about common repeated words and suggests shorter phrases such as “before” for “prior to.” The prose warnings are advisory. The Go linter’s `revive` rules check the opening names of documented declarations and packages. Review each comment against the behavior callers rely on.
