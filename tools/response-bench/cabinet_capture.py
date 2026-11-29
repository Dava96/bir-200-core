import argparse
import json
from pathlib import Path

import numpy as np
import sounddevice as sd

from bench_support import open_bridge, usb_endpoints


def capture(out, executable):
    rate, period, drive = 44100, 8192, 0.105
    bins = np.arange(1, int(np.floor(20000 * period / rate)) + 1)
    index = np.arange(len(bins))
    spectrum = np.zeros(period // 2 + 1, dtype=complex)
    spectrum[bins] = np.exp(-1j * np.pi * index * (index - 1) / len(bins))
    wave = np.fft.irfft(spectrum, n=period)
    wave = (wave / max(abs(wave))).astype(np.float32)
    stereo = np.column_stack((wave, wave))
    hz = bins * rate / period
    capture_device, playback_device = usb_endpoints()
    out.mkdir(parents=True)
    bridge = open_bridge(executable)

    def receive():
        line = bridge.stdout.readline()
        if not line:
            raise RuntimeError("Core bridge stopped replying")
        return json.loads(line)

    def measure(selection, amplitude, label):
        cfg = dict(Model=0, Gain=20, Switch=0, Solo=False, Level=50, SoloLevel=50,
                   Bass=50, Middle=50, Treble=50, CabA=selection, CabB=0)
        bridge.stdin.write(json.dumps(cfg) + "\n")
        bridge.stdin.flush()
        if receive() != cfg:
            raise RuntimeError("Core bridge acknowledged different settings")
        result = None
        for periods in (4, 6, 8):
            played = np.tile(stereo * amplitude, (periods, 1))[:period * periods - period // 2]
            y = sd.playrec(played, rate, channels=2, device=(capture_device, playback_device), blocking=True)
            if sd.get_status():
                continue
            windows = y[-2 * period:].reshape(2, period, 2)
            fft = np.fft.rfft(windows, axis=1)[:, bins, :] * 2 / period
            mag = 20 * np.log10(np.maximum(abs(fft), 1e-9))
            valid = (np.min(mag, axis=0) > -95) & ((hz >= 80) & (hz <= 8000))[:, None]
            change = abs(mag[1] - mag[0])
            stable = float(np.percentile(change[valid], 95)) if np.any(valid) else None
            peak = float(np.max(abs(windows)))
            ratio = np.divide(fft[:, :, 0], fft[:, :, 1], out=np.zeros_like(fft[:, :, 0]),
                              where=abs(fft[:, :, 1]) > 1e-12).mean(axis=0)
            result = dict(**cfg, label=label, grid="cab", drive=amplitude,
                          dbfs=mag.mean(axis=0).round(4).T.tolist(), window_p95_db=stable, peak=peak,
                          ratio_real=ratio.real.round(8).tolist(), ratio_imag=ratio.imag.round(8).tolist())
            if peak >= .98 or (stable or 0) <= .45:
                break
        if result is None:
            raise RuntimeError(f"Audio capture failed for cabinet {selection}")
        if result["peak"] >= .98 or (result["window_p95_db"] or 0) > .75:
            raise RuntimeError(f"Clipped or unstable cabinet measurement for selection {selection}")
        return result

    try:
        start = receive()
        (out / "start.json").write_text(json.dumps(start, indent=2), encoding="utf-8")
        catalog = start["catalog"]
        (out / "manifest.json").write_text(json.dumps(dict(
            sample_rate=rate, period_samples={"cab": period}, cab_drive=drive,
            frequency_hz={"cab": hz.tolist()}, cabinet_names=catalog, cabinet_adjust=0,
        ), indent=2), encoding="utf-8")
        with (out / "captures.jsonl").open("x", encoding="utf-8") as log:
            def save(row):
                log.write(json.dumps(row, separators=(",", ":")) + "\n")
                log.flush()

            save(measure(0, 0, "noise"))
            save(measure(0, drive, "cab-reference"))
            for selection in range(1, len(catalog)):
                save(measure(selection, drive, "cabinet"))
                if selection % 12 == 0 or selection == len(catalog) - 1:
                    save(measure(0, drive, "cab-reference"))
                    print(f"{selection}/{len(catalog) - 1} factory cabinets", flush=True)
            save(dict(grid="cab", label="bank-complete"))
    finally:
        bridge.stdin.close()
        receipt = bridge.stdout.read()
        code = bridge.wait()
        (out / "restore.json").write_text(receipt, encoding="utf-8")
        if code or not receipt or not json.loads(receipt).get("restored") or not json.loads(receipt).get("storedVerified"):
            raise RuntimeError("Core did not verify device restoration")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("output", type=Path)
    parser.add_argument("--bridge", type=Path, default=Path(__file__).with_name("bench-bridge.exe"))
    args = parser.parse_args()
    capture(args.output, args.bridge)


if __name__ == "__main__":
    main()
