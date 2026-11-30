# Deterministic patch round trips

The matrix covers the desktop patch domains independently: `amp`, `noise`, `loop`, `cabinet`, `eq`, and `ambience`. The `smoke` profile checks three memories with representative endpoints and interior values. The `full` profile covers each supported value of each control. It uses as many banks as necessary, omits the selected memory from every bank, and includes only populated user IR slots.

Core's Go tests apply each full matrix through the production codecs. The verifier derives the expected bytes separately from the [documented block layout](../../.agents/skills/ir200-alb-analysis/references/alb-format.md) and compares every memory and non-patch section, including unknown data. The desktop runner uses the same matrix but applies the edits through the editor.

To run a single core domain, use `go test ./internal/patchroundtrip -run TestFullDomains/eq`.

## Generate and verify a bank

From the core root, use a new output directory:

```powershell
go run ./tools/patch-roundtrip plan -domain ambience -profile smoke -dir C:/Temp/ir200-ambience
go run ./tools/patch-roundtrip verify -dir C:/Temp/ir200-ambience
```

Run the second command after the desktop has edited and saved every case in `plan.json`. The generated `original.alb` is the immutable reference. The `bank-*.alb` files initially contain copies for editing. To supply an existing complete revision 0000 file, add `-baseline PATH` when creating the plan. Without that flag, the command uses the committed [FRESH.alb fixture](../../internal/patchroundtrip/testdata/FRESH.alb). This captured revision 0000 bank has 128 memories and empty user IR slots. Cabinet plans add synthetic IR entries to the working copy so the tests can exercise every slot.

## Fuzz stored channel isolation

The Cabinet and EQ fuzz targets vary the memory, channel, link state, and setting within the values covered by the matrix. They start from `FRESH.alb` and compare the complete encoded patch after each edit. Channel B edits occur while unlinked. A linked test case for channel B restores the link after the edit and checks both stored channels again.

This tests interactions between known choices. Values supported by the codec describe its current contract. The accepted range on a firmware revision requires device evidence.

```powershell
go test ./internal/patchroundtrip -run '^$' -fuzz '^FuzzCabinetChannelIsolation$' -fuzztime 15s
go test ./internal/patchroundtrip -run '^$' -fuzz '^FuzzEQChannelIsolation$' -fuzztime 15s
```

## Verify with a physical IR-200

Run from Windows with the BOSS MIDI driver and a C/C++ compiler for RtMidi. Enable CGO. Keep the front panel stable during transfer. If the pedal has unsaved panel edits, resolve them before continuing.

```powershell
$env:CGO_ENABLED = '1'
go run -tags roundtrip_hardware ./tools/patch-roundtrip capture -out C:/Temp/ir200-current.alb
```

Supply that file as the baseline to the desktop runner. After the desktop has saved and reopened the domain banks, run:

```powershell
go run -tags roundtrip_hardware ./tools/patch-roundtrip pedal -dir C:/Temp/ir200-ambience -write-device
```

The command first verifies the desktop files and checks the connected pedal against the captured baseline. It creates and verifies a separate `device-original.alb` before writing. It loads and independently reads back each desktop-saved bank, then restores and verifies the original, including the selected memory. On a failed write or Ctrl+C, restoration uses a fresh timeout. A forced process stop or disconnection can interrupt recovery. Keep the recovery ALB until the original pedal state is verified. If the runner cannot reconnect, use BOSS IR Loader to restore that file. Use a fresh output directory for a new run.
