# IR-200 response bench

The [original bench archive](exports-20261128.zip) contains all nine processed inputs to the calibration generator, with the original paths and file contents. The ZIP is about 18 MB. It contains measurement tables and the amp model manifest.

## Rebuild the bundled calibration

Run from the repository root. The Go generator reads the archive directly.

```sh
go run ./tools/build-response-calibration tools/response-bench/exports-20261128.zip rebuilt-calibration.json.gz
```

Compare the result with `response/estimate/calibration.json.gz` using your platform's file comparison or hash command. For example, in PowerShell:

```powershell
(Get-FileHash rebuilt-calibration.json.gz).Hash -eq (Get-FileHash response/estimate/calibration.json.gz).Hash
```

## Repeat the bench on an IR-200

Connect an IR-200 to Windows x64 using the BOSS VENDOR USB driver. Configure the Windows DRY playback and EFX recording endpoints for stereo at 44.1 kHz. The Go tool uses core's [WASAPI transport](../../response/wasapi/README.md) and MIDI session. Install the Go version specified in the root `go.mod` and a Windows GCC/G++ toolchain for the MIDI driver.

Run from the repository root in PowerShell:

```powershell
$env:CGO_ENABLED = '1'
go run -tags ir200bench ./tools/response-bench -out "$env:TEMP/ir200-bench"
if ($LASTEXITCODE -ne 0) { throw 'Bench capture failed' }
go run ./tools/build-response-calibration "$env:TEMP/ir200-bench" "$env:TEMP/ir200-new-calibration.json.gz"
```

Use a new output directory for each run. Keep the selected memory and Windows endpoint settings fixed. The tool changes the live edit buffer during the sweep, then restores and verifies the live and stored patch on exit, including after Ctrl+C. Record the firmware and driver versions with the exports.

The tool covers the amp gain and level grids, tone controls and interactions, and all 155 factory cabinets. It uses the [bench grids and control settings](../../response/estimate/README.md#repeat-the-bench-measurements) with core's broadband waveform and qualification for new captures. The cabinet sweep uses the dense quadratic-phase waveform and interpolates the complex THRU reference between batches. Fresh output can differ with the stimulus phase, qualification, firmware, driver, or individual pedal. Use the original ZIP to reproduce the bundled calibration.
