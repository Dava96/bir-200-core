import argparse
import json
from pathlib import Path
import time

import numpy as np
import sounddevice as sd

from bench_support import open_bridge, usb_endpoints

parser = argparse.ArgumentParser()
parser.add_argument("output", type=Path)
parser.add_argument("--models", nargs="*", type=int, default=list(range(12)))
parser.add_argument("--drive", type=float, default=0.020)
parser.add_argument("--recheck", type=Path)
parser.add_argument("--middle", action="store_true")
parser.add_argument("--bridge", type=Path, default=Path(__file__).with_name("bench-bridge.exe"))
args = parser.parse_args()
earlier = [json.loads(s) for s in args.recheck.read_text().splitlines()] if args.recheck else []
models = ["THRU", "NATURAL", "JC-120", "TWIN COMBO", "DIAMOND AMP", "TWEED COMBO", "X-HI GAIN", "BRITISH STACK", "BGR UB METAL", "NATURAL BASS", "X-DRIVE BASS", "CONCERT BASS"]
switches = ["LOW", "MIDDLE", "HIGH"]
gains = [0, 20, 60, 90, 120]
rate, period = 44100, 8192
bins = np.unique(np.rint(np.geomspace(25, 16000, 113) * period / rate).astype(int))
harmonics = 185 * np.arange(1, 11)
t = 2 * np.pi * np.arange(period) / period
rng = np.random.default_rng(200)
wave = np.sin(bins[:, None] * t + rng.uniform(0, 2*np.pi, len(bins))[:, None]).sum(axis=0)
wave /= np.max(np.abs(wave))
sine = np.sin(harmonics[0] * t)
sine_drive = np.sqrt(2 * np.mean((wave * args.drive)**2))
capture, playback = usb_endpoints()
out = args.output
out.mkdir(exist_ok=False)

def db(magnitude):
    return 20 * np.log10(np.maximum(magnitude, 1e-9))

input_bands = db(abs(np.fft.rfft(wave * args.drive)[bins]) * 2/period)
(out / "manifest.json").write_text(json.dumps(dict(sample_rate=rate, period=period,
    frequencies_hz=(bins*rate/period).tolist(), input_dbfs=input_bands.tolist(),
    stimulus_peak=args.drive, sine_peak=sine_drive, sine_frequency_hz=harmonics[0]*rate/period,
    route="USB DRY playback to EFX capture, stereo Windows WASAPI in VENDOR mode",
    driver_version="1.0.0.0", firmware_version=None,
    model_names=models, selected_models=args.models, gain_values=[60] if args.middle else gains,
    switch_names=switches, middle_level_pass=args.middle), indent=2))

def capture_setting(measure_sine, silence):
    parts = [np.tile(wave * args.drive, 4)]
    if measure_sine:
        parts.append(np.tile(sine * sine_drive, 4))
    parts.append(np.zeros(period // 2))
    signal = np.concatenate(parts)
    if silence:
        signal[:] = 0
    data = np.column_stack((signal, signal)).astype(np.float32)
    for _ in range(3):
        y = sd.playrec(data, rate, channels=2, device=(capture, playback), blocking=True)
        if not sd.get_status():
            break
    else:
        raise RuntimeError(str(sd.get_status()))
    windows = lambda start: np.stack([y[(start+j)*period:(start+j+1)*period] for j in (1,2,3)])
    def magnitude(start, indices):
        f = np.fft.rfft(windows(start), axis=1)
        return np.median(np.abs(f[:, indices, :]), axis=0).T * (2/period)
    band_dbfs = db(magnitude(0,bins)).round(4)
    row = dict(bands_dbfs=band_dbfs.tolist(), peak=float(np.max(np.abs(y))))
    if measure_sine:
        h = magnitude(4,harmonics)
        row["harmonics_dbfs"] = db(h).round(4).tolist()
    return row

def plan(m):
    base = dict(Model=m,Gain=20,Switch=0,Bass=50,Middle=50,Treble=50,Level=50,Solo=False,SoloLevel=50)
    yield "silence", base, False
    for g in gains:
        for s in range(3):
            yield "grid", dict(base,Gain=g,Switch=s), g in (20,60,120)
    for g in (20,120):
        for s in range(3):
            yield "solo", dict(base,Gain=g,Switch=s,Solo=True), True
    for g,s in ((20,0),(120,2)):
        for level in (0,25,75,100):
            yield "level", dict(base,Gain=g,Switch=s,Level=level), level>0
        for solo_level in (0,25,75,100):
            yield "solo-level", dict(base,Gain=g,Switch=s,Solo=True,SoloLevel=solo_level), True
        yield "solo-repeat", dict(base,Gain=g,Switch=s,Solo=True), True
        yield "reference-repeat", dict(base,Gain=g,Switch=s), True

def middle_plan(m):
    base = dict(Model=m,Gain=60,Switch=1,Bass=50,Middle=50,Treble=50,Level=50,Solo=False,SoloLevel=50)
    yield "silence", base, False
    yield "grid", base, True
    yield "solo", dict(base,Solo=True), True
    for level in (0,25,75,100):
        yield "level", dict(base,Level=level), level in (25,100)
        yield "solo-level", dict(base,Solo=True,SoloLevel=level), level in (0,100)
    yield "solo-repeat", dict(base,Solo=True), False
    yield "reference-repeat", base, False

def selected_plan(m):
    planned = list(middle_plan(m) if args.middle else plan(m))
    if not args.recheck:
        return planned
    prior = [r for r in earlier if r["Model"] == m]
    clipped = [r for r in prior if r["peak"] >= .99]
    if not clipped:
        return []
    def key(r):
        return (r["Gain"],r["Switch"],r["Level"],r["Solo"],r["SoloLevel"])
    keep = set()
    for row in clipped:
        g,s,l,on,sl=key(row)
        keep.update([(g,s,l,on,sl),(g,s,50,False,50),(g,s,50,True,50),
                     (20,s,50,False,50),(g,0,50,False,50)])
        if row["test"] == "grid":
            nearby = (r for r in prior if r["Gain"]==g or r["Gain"]==20 and r["Switch"]==s)
            keep.update(key(r) for r in nearby)
    return [p for p in planned if p[0]=="silence" or key(p[1]) in keep]

def decode():
    reply=proc.stdout.readline()
    if not reply:
        raise RuntimeError("Core bridge closed its output")
    return json.loads(reply)

proc = open_bridge(args.bridge)
try:
    saved = decode()
    (out / "start.json").write_text(json.dumps(saved,indent=2))
    with (out / "captures.jsonl").open("x") as f:
        for m in args.models:
            selected = selected_plan(m)
            if not selected:
                continue
            over = 0
            for label, cfg, measure_sine in selected:
                proc.stdin.write(json.dumps(cfg)+"\n")
                proc.stdin.flush()
                if decode()!=cfg:
                    raise RuntimeError("Bridge acknowledged a different setting")
                time.sleep(.035)
                row=capture_setting(measure_sine, label=="silence")
                over += row["peak"]>=.99
                f.write(json.dumps(dict(**cfg, test=label, **row))+"\n")
                f.flush()
            print(f"{models[m]} complete, {over} clipped captures",flush=True)
finally:
    proc.stdin.close()
    ending=proc.stdout.read()
    status=proc.wait()
    (out / "restore.json").write_text(ending)
    if status or not ending or not json.loads(ending).get("restored"):
        raise RuntimeError(f"Core did not verify device restoration (exit {status})")
    print(ending.strip(),flush=True)
