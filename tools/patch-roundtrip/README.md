# Verify patch round trips

Use the round-trip runner to check that patch edits survive a save and reopen. The matrix covers `amp`, `noise`, `loop`, `cabinet`, `eq`, and `ambience` independently. The `smoke` profile checks three memories with representative values. The `full` profile covers every supported value of each control, using additional banks as needed. Plans omit the selected memory and exercise only populated user IR slots.

The core tests apply the matrix through the production codecs. The desktop runner applies the same matrix through the editor. The verifier derives its expected bytes from the block layout and checks every memory and non-patch section, including unknown data. [IR-200 block layout](../../.agents/skills/ir200-alb-analysis/references/alb-format.md)

## Generate and verify a bank

1. From the core repository root, generate an edit plan in a new output directory.

   ```powershell
   go run ./tools/patch-roundtrip plan -domain ambience -profile smoke -dir C:/Temp/ir200-ambience
   ```

2. Apply every case in `plan.json` through the desktop editor, then save and reopen the `bank-*.alb` files. Keep `original.alb` as the unchanged reference.
3. Verify the saved banks.

   ```powershell
   go run ./tools/patch-roundtrip verify -dir C:/Temp/ir200-ambience
   ```

To plan against an existing complete revision `0000` backup, pass `-baseline PATH` to `plan`. Without that flag, the runner uses a committed backup with 128 memories and empty user IR slots. Cabinet plans populate synthetic IR entries for the slot tests. [Committed fixture](../../internal/patchroundtrip/testdata/FRESH.alb)

## Run codec and channel isolation tests

Run a single domain with `go test ./internal/patchroundtrip -run TestFullDomains/eq`.

The cabinet and equalizer fuzz tests vary memory, edit channel, link state, and setting. They compare the entire encoded patch after each edit. For linked channel B cases, the test edits channel B while unlinked, restores the link, and checks both stored channels. The tests exercise values supported by the codec. To confirm what a firmware revision accepts, test against the physical pedal.

```powershell
go test ./internal/patchroundtrip -run '^$' -fuzz '^FuzzCabinetChannelIsolation$' -fuzztime 15s
go test ./internal/patchroundtrip -run '^$' -fuzz '^FuzzEQChannelIsolation$' -fuzztime 15s
```

## Verify with a physical IR-200

On Windows, install the BOSS driver and put a C and C++ toolchain on your path for RtMidi. Save or discard unsaved changes before starting and leave the pedal controls alone during transfers.

1. Enable `cgo` and capture the current pedal state.

   ```powershell
   $env:CGO_ENABLED = '1'
   go run -tags roundtrip_hardware ./tools/patch-roundtrip capture -out C:/Temp/ir200-current.alb
   ```

2. Supply the capture as the baseline for the desktop runner. Have the desktop runner edit, save, and reopen the domain banks.
3. Run the hardware check against the directory from that desktop run. The `-write-device` flag authorizes temporary writes to the connected pedal.

   ```powershell
   go run -tags roundtrip_hardware ./tools/patch-roundtrip pedal -dir C:/Temp/ir200-ambience -write-device
   ```

The command verifies the desktop files and confirms the pedal still matches the baseline. It creates and verifies `device-original.alb` before writing. It loads and reads back each saved bank, then restores and verifies the original state, including the selected memory.

If a write fails or you press **Ctrl+C**, the runner attempts restoration with a fresh timeout. A forced stop or disconnection can interrupt recovery. Keep `device-original.alb` until you confirm the original pedal state. If the runner can't reconnect, restore the file with BOSS IR Loader. Use a new output directory for each run.
