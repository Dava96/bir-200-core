# IR-200 response bench

The [original processed exports](exports-20261128.zip) are the nine inputs to the Go calibration generator. The ZIP preserves the original file contents and paths. It contains measurement tables and the amp model manifest. Capture logs, patch snapshots, and machine-specific setup files are outside the archive.

## Rebuild the bundled calibration

Run these commands in PowerShell from the repository root. No hardware or Python is required for this step.

```powershell
$exports = Join-Path $env:TEMP ("ir200-exports-" + [guid]::NewGuid())
Expand-Archive tools/response-bench/exports-20261128.zip $exports
$rebuilt = Join-Path $exports 'calibration.json.gz'
go run ./tools/build-response-calibration $exports $rebuilt
if ($LASTEXITCODE -ne 0) { throw 'Calibration generation failed' }
if ((Get-FileHash $rebuilt).Hash -ne (Get-FileHash response/estimate/calibration.json.gz).Hash) {
    throw 'The rebuilt calibration differs from the bundled asset'
}
```

On other platforms, extract the ZIP with the platform archive tool and pass the extracted directory to the same Go command.

## Repeat the captures

Use the [bench settings and protocol](../../response/estimate/README.md#repeat-the-bench-measurements). Connect an IR-200 by USB to Windows with the BOSS VENDOR driver. The scripts look for the stereo Windows WASAPI playback endpoint named **DRY (IR-200)** and recording endpoint named **EFX (IR-200)** at 44.1 kHz. Keep the pedal on the same memory during each capture and record the firmware and driver versions with the output.

The bridge changes the live edit buffer and restores it when the capture process closes its input, including on a normal Ctrl+C interruption. It verifies the restored buffer, selected memory, and stored patch. Check that each capture writes a `restore.json` receipt with `restored` and `storedVerified` set to true before continuing.

Install Go as specified in the root `go.mod`, a Windows GCC/G++ toolchain for the RtMidi bridge, and Python 3.13. Run the following from the repository root in PowerShell. The Python dependencies are pinned in [requirements.txt](requirements.txt).

```powershell
$tools = 'tools/response-bench'
$run = Join-Path $env:TEMP ("ir200-bench-" + [guid]::NewGuid())
New-Item -ItemType Directory $run | Out-Null
py -3.13 -m venv "$run/venv"
$python = Join-Path $run 'venv/Scripts/python.exe'
& $python -m pip install -r "$tools/requirements.txt"
$env:CGO_ENABLED = '1'
$env:PYTHONUTF8 = '1'
$bridge = Join-Path $run 'bench-bridge.exe'
go build -tags ir200bench -o $bridge ./tools/response-bench/bridge
```

Run each block in order. Stop if a command fails. The scripts generate their periodic stimuli from fixed settings and export the measurements into a new directory.

### Amp baseline and level sweeps

```powershell
& $python "$tools/baseline_capture.py" "$run/baseline" --bridge $bridge
& $python "$tools/baseline_analyze.py" "$run/baseline" "$run/baseline"
& $python "$tools/baseline_capture.py" "$run/baseline/gain-60-middle" --middle --bridge $bridge
& $python "$tools/baseline_analyze.py" "$run/baseline/gain-60-middle" "$run/baseline/gain-60-middle"
```

### Tone controls and interactions

```powershell
$tone = "$run/baseline/tone-controls-by-gain-and-solo"
$checks = "$run/tone-checks"
$preview = "$run/baseline/tone-preview-validation"
$corrections = "$run/baseline/tone-interaction-corrections"

& $python "$tools/tone_capture.py" $tone --bridge $bridge
& $python "$tools/tone_capture.py" $checks --checks $tone --bridge $bridge
& $python "$tools/tone_analyze.py" $tone $tone --checks $checks
& $python "$tools/preview_capture.py" $preview $tone --bridge $bridge
& $python "$tools/preview_analyze.py" $preview $tone $preview
& $python "$tools/correction_capture.py" $corrections $tone $preview --bridge $bridge
& $python "$tools/correction_analyze.py" $corrections $preview $corrections
```

### Factory cabinets and new calibration

```powershell
$cabinets = "$run/baseline/dense-response-retest"
& $python "$tools/cabinet_capture.py" $cabinets --bridge $bridge
& $python "$tools/cabinet_analyze.py" $cabinets "$cabinets/dense-factory-cabinet-responses.csv"
go run ./tools/build-response-calibration "$run/baseline" "$run/calibration.json.gz"
```

Fresh hardware measurements can differ with firmware, driver, input drive, and unit. Use the original ZIP for a comparison against the bundled calibration.
