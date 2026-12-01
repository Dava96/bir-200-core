# Work with IR-200 backup files

Use the `backup` package to edit files exported by BOSS IR Loader. To work with a connected pedal, use the pedal package instead. [Pedal guide](../pedal/README.md)

## Edit and save a backup

1. Read the backup bytes and pass them to `backup.Decode`.
2. Call `file.Patch(memory)` with a memory number starting at 1. The returned patch is independent of the backup. Apply your changes, then call `file.SetPatch(memory, patch)`. System and table setters edit the in-memory backup directly.
3. Call `file.Encode()` to serialize the backup. It preserves unknown top-level sections, unknown patch blocks, empty IR slots, and existing encrypted coefficients. JSON whitespace and key order can change.

Use `file.ReplaceFile(path, expected, recovery)` when saving over an existing regular file. Pass the exact bytes you read or last saved at that path as `expected`. If the backup changed on disk, reopen it before reapplying your edits. To create a recovery copy, pass a `backup.RecoveryCopy` with an existing directory and a filename pattern such as `bank-recovery-*.alb`.

On success, use the returned `Contents` as the expected bytes for the next save. The result includes `RecoveryPath` once the copy completes, even if the replacement later fails. [Save API](../backup/replace.go)

## Share a patch with user IRs

1. Read the source patch with `file.Patch(memory)`. Call `file.BundlePatch(patch)` to include the IRs used by its active cabinets. Call the bundle's `Encode` method to write the validated JSON.
2. Call `backup.DecodePatchBundle` on import. Use the destination backup's `PreparePatchBundle` to remap slot references. It prefers IRs with identical coefficients, then unused empty slots.
3. Call `ApplyPatchBundleIRs` with the prepared bundle to populate the assigned slots. Decode the prepared `Patch` with `bank.DecodeValidatedPatch`, then call `SetPatch` with the destination memory. Save the backup to persist both changes.

Preparation returns the slots it would populate without modifying the backup. It returns an error if an IR needs a slot and none is free. [Bundle import API](../backup/patch_bundle_import.go)

## Import a WAV into a backup

Call `file.ImportWAV(slot, filename, wavBytes, channel)` with a slot number in 1–128. Select channel `0` for mono or stereo left and `1` for stereo right. Import into separate slots to keep both channels. The import replaces the chosen slot in memory. Save the backup to persist the change.

```go
if err := file.ImportWAV(1, "my-cabinet.wav", wavBytes, 0); err != nil {
    return err
}
encoded, err := file.Encode()
```

The importer accepts mono or stereo WAV at 44.1, 48, or 96 kHz. It supports 8-, 16-, 24-, and 32-bit integer PCM or 32-bit IEEE float samples. The first channel determines the onset for both channels. The importer uses up to 500 ms after the onset and rejects silence or clips too short to measure the normalization band.

The pedal display name uses up to 16 characters from the filename stem and substitutes `?` for non-ASCII characters. Stereo selections add `[L]` or `[R]`. The original filename field holds up to 127 UTF-8 bytes. To obtain native little-endian coefficient words, use `ir.ConvertWAV` for WAV input or `Slot.Coefficients` for existing backup entries.

Call `file.SwapImpulseResponseSlots(first, second)` to exchange two entries. You can move an IR by swapping it with an empty slot. Patches and cabinet favorites keep their original slot numbers. Save the backup to persist the swap.

## Go documentation style

Write a doc comment immediately before each new public API declaration. Start with a complete sentence that names the declaration and describes its purpose. Start package summaries with `Package name`. A type summary can begin with an article, as in “A File represents an IR-200 backup.” The first sentence should make sense on its own as a synopsis. [Go doc comments](https://go.dev/doc/comment) · [Backup example](../backup/file.go)

Document caller-visible behavior. For a backup edit, explain when changes take effect. For a pedal write, explain what can change after an error and how to retry. Put shared rules on the package or type, link to them from related methods, and show a worked example when call order matters. [Pedal recovery example](../pedal/patch.go)

Leave blank comment lines between paragraphs and on both sides of a `# Heading`. Indent code examples. Use `[File.Encode]` to link to a Go symbol and `[format guide]: URL` to define an external link on a separate line. Begin deprecation notices with `Deprecated:` and explain the reason or name a replacement. [Package sections](https://pkg.go.dev/io/fs#hdr-Path_Names) · [Deprecation example](https://pkg.go.dev/crypto/rc4#Cipher.Reset)

## Check documentation locally

Install Vale 3.29.0 and run the following commands from the repository root. [Vale release](https://github.com/vale-cli/vale/releases/tag/v3.29.0)

```console
vale --no-global sync
vale --no-global .
vale --no-global test --coverage .vale/styles/GoDoc
golangci-lint run ./...
```

The existing GoDoc rules check Go comments. Vale applies the Google style to the READMEs and this guide. These checks also run in Go CI. [Google style rules](https://vale.sh/explorer/Google) · [GoDoc rules](../.vale/styles/GoDoc)
