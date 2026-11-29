import argparse
import json
from pathlib import Path
import time

import numpy as np
import sounddevice as sd

from bench_support import open_bridge, usb_endpoints

parser = argparse.ArgumentParser()
parser.add_argument("out", type=Path)
parser.add_argument("--models", nargs="+", type=int, default=list(range(12)))
parser.add_argument("--gains", nargs="+", type=int, default=[20,60,120])
parser.add_argument("--bridge", type=Path, default=Path(__file__).with_name("bench-bridge.exe"))
parser.add_argument("--resume", action="store_true")
parser.add_argument("--checks", type=Path)
args = parser.parse_args()
initial = [json.loads(line) for line in (args.checks/"captures.jsonl").read_text().splitlines()] if args.checks else []
rate, period, drive = 44100, 8192, 0.020
names = ["THRU","NATURAL","JC-120","TWIN COMBO","DIAMOND AMP","TWEED COMBO","X-HI GAIN","BRITISH STACK","BGR UB METAL","NATURAL BASS","X-DRIVE BASS","CONCERT BASS"]
modes = ["LOW","MIDDLE","HIGH"]
controls = ["Bass","Middle","Treble"]
bins = np.unique(np.rint(np.geomspace(25,16000,113)*period/rate).astype(int))
t = 2*np.pi*np.arange(period)/period
rng = np.random.default_rng(200)
wave = np.sin(bins[:,None]*t + rng.uniform(0,2*np.pi,len(bins))[:,None]).sum(axis=0)
wave = (wave*drive/np.max(abs(wave))).astype(np.float32)
pulse = np.column_stack((wave,wave))
capture, playback = usb_endpoints()
out = args.out
out.mkdir(exist_ok=args.resume, parents=True)
history = [json.loads(line) for line in (out/"captures.jsonl").read_text().splitlines()] if args.resume else []
completed = {}
for old in history:
    if old["peak"] < .98 and old["control"] != "silence":
        group = tuple(old[k] for k in ("Model","Gain","Switch","Level"))
        completed.setdefault(group,set()).add((old["Solo"],old["control"],old["value"]))
done = {key[:3] for key,conditions in completed.items() if len(conditions)==16}
(out/"manifest.json").write_text(json.dumps(dict(rate_hz=rate, period_samples=period, stimulus_peak=drive,
    frequencies_hz=(bins*rate/period).tolist(), models=names, modes=modes, gains=args.gains, selected_models=args.models,
    route="USB DRY to EFX, stereo Windows WASAPI VENDOR driver 1.0.0.0", firmware_version=None,
    amp_level_nominal=50, solo_level=50, levels_for_headroom=[35,25,15]),indent=2))

def fft(samples):
    return 20*np.log10(np.maximum(abs(np.fft.rfft(samples,axis=0)[bins]).T*2/period,1e-9))

def audio(active=True):
    stimulus = np.tile(pulse, (6,1))[:period*(11 if args.checks else 7)//2].copy()
    if not active:
        stimulus.fill(0)
    y=sd.playrec(stimulus,rate,channels=2,device=(capture,playback),blocking=True)
    if sd.get_status():
        raise RuntimeError(str(sd.get_status()))
    windows=y[-2*period:].reshape((2,period,2))
    sig=np.stack([fft(w) for w in windows])
    valid=(np.min(sig,axis=0)>-95) & ((bins*rate/period>=80)&(bins*rate/period<=8000))
    quality=float(np.percentile(abs(sig[1]-sig[0])[valid],95)) if np.any(valid) else None
    return dict(bands_dbfs=np.mean(sig,axis=0).round(4).tolist(), peak=float(np.max(np.abs(windows))), repeat_window_p95_db=quality)

def read_reply():
    raw=process.stdout.readline()
    if not raw:
        raise RuntimeError("Core bridge stopped")
    return json.loads(raw)

def apply(cfg):
    process.stdin.write(json.dumps(cfg)+"\n")
    process.stdin.flush()
    if read_reply()!=cfg:
        raise RuntimeError("Mismatched bridge acknowledgment")

def capture_state(cfg, control, value, active=True):
    apply(cfg)
    row = None
    for _ in range(3):
        try:
            row=audio(active)
        except RuntimeError:
            continue
        quality=row["repeat_window_p95_db"]
        if not active or quality is None or quality<=.45 or row["peak"]>=.98:
            return dict(**cfg, control=control, value=value, **row)
    if row is not None:
        return dict(**cfg, control=control, value=value, **row)
    raise RuntimeError(f"Audio capture failed: {cfg}")

def states(m,g,s,on,level):
    base=dict(Model=m, Gain=g, Switch=s, Level=level, Solo=on, SoloLevel=50, Bass=50, Middle=50, Treble=50)
    yield base,"reference",50
    for i,c in enumerate(controls):
        for v in ((0,100) if i%2==0 else (100,0)):
            yield dict(base,**{c:v}),c,v
    yield base,"reference-repeat",50

def run_checks(save):
    current={}
    for r in initial:
        if r["control"]=="silence" or r["peak"]>=.98:
            continue
        triplet=tuple(r[k] for k in ("Model","Gain","Switch","Level"))
        current.setdefault(triplet,{})[r["Solo"],r["control"],r["value"]]=r
    picked={}
    for context, values in sorted(current.items()):
        if len(values)==16:
            picked[context[:3]]=(context[3],values)
    if len(picked)!=105:
        raise RuntimeError(f"Expected 105 primary contexts, found {len(picked)}")
    def save_state(cfg,c,v,label):
        row=capture_state(cfg,c,v)
        save(dict(**row,capture_pass=label))
        return row
    for (m,g,s),(lev,values) in picked.items():
        for on in (False,True):
            planned=list(states(m,g,s,on,lev))
            failed=[i for i,(_,c,v) in enumerate(planned)
                    if (values[on,c,v]["repeat_window_p95_db"] or 0)>.75]
            first=np.array(values[on,"reference",50]["bands_dbfs"])
            last=np.array(values[on,"reference-repeat",50]["bands_dbfs"])
            mask=(np.minimum(first,last)>-105)&((bins*rate/period>=80)&(bins*rate/period<=8000))
            moved=np.any(mask) and np.percentile(abs(first-last)[mask],95)>.5
            if not failed and not moved:
                continue
            selected=planned if moved or any(i in (0,7) for i in failed) else [planned[i] for i in [0]+failed+[7]]
            checked=[save_state(*item,"window-recheck") for item in selected]
            print(f"Rechecked {names[m]} {g} {modes[s]} solo={on}: {len(checked)} states",flush=True)
    checks=[(1,20,0),(3,60,1),(6,60,2),(7,120,2),(9,120,2),(11,60,1)]
    for m,g,s in checks:
        lev,_=picked[m,g,s]
        lower={50:35,35:25,25:15,15:10}[lev]
        for on in (False,True):
            for item in states(m,g,s,on,lower):
                save_state(*item,"headroom-level")
        print(f"Headroom control {names[m]} {g} {modes[s]}: Level {lev} and {lower}",flush=True)

process=open_bridge(args.bridge)
try:
    snap=read_reply()
    if args.resume and json.loads((out/"start.json").read_text())!=snap:
        raise RuntimeError("MIDI start state changed since the preceding run")
    if args.checks and json.loads((args.checks/"start.json").read_text())!=snap:
        raise RuntimeError("Start patch differs from the main pass")
    (out/"start.json").write_text(json.dumps(snap,indent=2))
    with (out/"captures.jsonl").open("a" if args.resume else "x") as output:
        def save(row):
            output.write(json.dumps(row)+"\n")
            output.flush()
        if args.checks:
            run_checks(save)
        for m in ([] if args.checks else args.models):
            if not any(r["Model"]==m and r["control"]=="silence" for r in history):
                board=dict(Model=m,Gain=20,Switch=0,Level=50,Solo=False,SoloLevel=50,Bass=50,Middle=50,Treble=50)
                save(capture_state(board,"silence",50,False))
            gains=[args.gains[0]] if m==0 else ([0]+args.gains if m==11 else args.gains)
            for g in gains:
                for s in range(3):
                    if (m,g,s) in done:
                        continue
                    for lev in (50,35,25,15):
                        clipped=False
                        for on in (False,True):
                            for cfg,c,v in states(m,g,s,on,lev):
                                row=capture_state(cfg,c,v)
                                save(row)
                                if row["peak"]>=.98:
                                    clipped=True
                                    break
                            if clipped:
                                break
                        if not clipped:
                            print(f"{names[m]} | Gain {g} | {modes[s]} | Level {lev}",flush=True)
                            break
                    else:
                        raise RuntimeError(f"All levels clipped for {names[m]} {g} {modes[s]}")
finally:
    process.stdin.close()
    result=process.stdout.read()
    exit_code=process.wait()
    (out/"restore.json").write_text(result)
    if exit_code or not result or not json.loads(result).get("storedVerified"):
        raise RuntimeError("Core did not confirm restoration")
    print(result.strip(),flush=True)
