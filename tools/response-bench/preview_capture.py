import argparse
import csv
import json
from pathlib import Path

import numpy as np
import sounddevice as sd

from bench_support import open_bridge, usb_endpoints

parser=argparse.ArgumentParser()
parser.add_argument("out",type=Path)
parser.add_argument("archive",type=Path)
parser.add_argument("--resume",action="store_true")
parser.add_argument("--bridge",type=Path,default=Path(__file__).with_name("bench-bridge.exe"))
args=parser.parse_args()

old=json.loads((args.archive/"manifest.json").read_text())
rate,period,drive=old["rate_hz"],old["period_samples"],old["stimulus_peak"]
names,modes=old["models"],old["modes"]
hz=np.array(old["frequencies_hz"])
bins=np.rint(hz*period/rate).astype(int)
t=2*np.pi*np.arange(period)/period
rng=np.random.default_rng(200)
wave=np.sin(bins[:,None]*t+rng.uniform(0,2*np.pi,len(bins))[:,None]).sum(axis=0)
wave=(wave*drive/np.max(abs(wave))).astype(np.float32)
pulse=np.column_stack((wave,wave))
center=(50,50,50)
controls=("Bass","Middle","Treble")
contexts=[(20,0,False),(60,1,False),(60,1,True),(120,2,True)]
anchors=[tuple(v if j==i else 50 for j in range(3)) for i in range(3) for v in (0,100)]
singles=[tuple(v if j==i else 50 for j in range(3)) for i in range(3) for v in (25,75)]
endpoint_pairs=[(0,100,50),(100,50,0),(50,0,100)]
endpoint_triples=[(0,0,0),(100,100,100),(100,0,100)]
intermediate_pairs=[(25,75,50),(75,50,25),(50,25,75)]
intermediate_triples=[(25,25,25),(75,75,75),(75,25,75)]
plan=[("reference",center),*(("anchor",q) for q in anchors),*(("interpolation",q) for q in singles),
      *(("endpoint pair",q) for q in endpoint_pairs),*(("endpoint triple",q) for q in endpoint_triples),
      *(("intermediate pair",q) for q in intermediate_pairs),*(("intermediate triple",q) for q in intermediate_triples),
      ("reference-repeat",center)]
bypass_plan=[("reference",center),("interpolation",(25,50,50)),("endpoint triple",(100,100,100)),
             ("intermediate triple",(75,25,75)),("reference-repeat",center)]
covered={"0":[contexts[0]],**{str(i):contexts for i in range(1,len(names))}}
old_levels={}
with (args.archive/"contexts.csv").open(encoding="utf-8",newline="") as f:
    for r in csv.DictReader(f):
        old_levels[names.index(r["amp"]),int(r["gain"]),modes.index(r["mode"]),r["solo"]=="True"]=int(r["amp_level"])

input_device, output_device = usb_endpoints()

out=args.out
out.mkdir(exist_ok=args.resume,parents=True)
manifest=dict(rate_hz=rate,period_samples=period,stimulus_peak=drive,frequencies_hz=hz.tolist(),
              amp_names=names,mode_names=modes,contexts=covered,active_plan=plan,bypass_plan=bypass_plan,
              training_dataset=args.archive.name,solo_level=50,route="USB DRY to EFX, WASAPI VENDOR driver 1.0.0.0",
              firmware_version=None,full_scale_ceiling=.98)
(out/"manifest.json").write_text(json.dumps(manifest,indent=2))
past=[json.loads(line) for line in (out/"captures.jsonl").read_text().splitlines()] if args.resume else []
done={tuple(r[k] for k in ("Model","Gain","Switch","Solo")) for r in past if r["test"]=="accepted"}

def read_reply():
    line=bridge.stdout.readline()
    if not line:
        raise RuntimeError("Core bridge stopped")
    return json.loads(line)

def spectrum(y):
    return 20*np.log10(np.maximum(abs(np.fft.rfft(y,axis=0)[bins]).T*2/period,1e-9))

def audio(length,active):
    source=np.tile(pulse,(length+1,1))[:length*period-period//2].copy()
    if not active:
        source.fill(0)
    recorded=sd.playrec(source,rate,channels=2,device=(input_device,output_device),blocking=True)
    if sd.get_status():
        raise RuntimeError(str(sd.get_status()))
    windows=recorded[-2*period:].reshape(2,period,2)
    d=np.stack([spectrum(w) for w in windows])
    stable_mask=(np.min(d,axis=0)>-95)&((hz>=80)&(hz<=8000))
    quality=float(np.percentile(abs(d[1]-d[0])[stable_mask],95)) if np.any(stable_mask) else None
    return dict(bands_dbfs=np.mean(d,axis=0).round(4).tolist(),peak=float(np.max(abs(windows))),window_p95_db=quality)

def collect(cfg,label,force_long=False):
    bridge.stdin.write(json.dumps(cfg)+"\n")
    bridge.stdin.flush()
    if read_reply()!=cfg:
        raise RuntimeError("Core bridge acknowledged different settings")
    result=None
    for periods in ((6,8,10) if force_long else (4,6,8)):
        try:
            result=audio(periods,label!="silence")
        except RuntimeError:
            continue
        if result["peak"]>=.98 or (result["window_p95_db"] or 0)<=.45:
            break
    if result is None:
        raise RuntimeError(f"Capture failed for {cfg}")
    return dict(**cfg,test=label,**result)

def config(model,gain,mode,solo,level,knobs):
    return dict(Model=model,Gain=gain,Switch=mode,Solo=solo,Level=level,SoloLevel=50,
                **dict(zip(controls,knobs)))

bridge=open_bridge(args.bridge)
try:
    start=read_reply()
    if args.resume and json.loads((out/"start.json").read_text())!=start:
        raise RuntimeError("Start patch does not match the preceding pass")
    (out/"start.json").write_text(json.dumps(start,indent=2))
    with (out/"captures.jsonl").open("a" if args.resume else "x") as f:
        def save(row):
            f.write(json.dumps(row)+"\n")
            f.flush()
        for m in range(len(names)):
            if not any(r["Model"]==m and r["test"]=="silence" for r in past):
                save(collect(config(m,*contexts[0],50,center),"silence"))
            for g,s,on in covered[str(m)]:
                key=(m,g,s,on)
                if key in done:
                    continue
                requested=old_levels[key]
                for level in [v for v in (50,35,25,15,10) if v<=requested]:
                    measured=[]
                    planned=plan if m else bypass_plan
                    for label,knobs in planned:
                        cfg=config(m,g,s,on,level,knobs)
                        row=collect(cfg,label)
                        save(row)
                        measured.append(row)
                        if row["peak"]>=.98:
                            break
                    if len(measured)!=len(planned) or measured[-1]["peak"]>=.98:
                        continue
                    first,last=np.array(measured[0]["bands_dbfs"]),np.array(measured[-1]["bands_dbfs"])
                    use=(np.minimum(first,last)>-105)&((hz>=80)&(hz<=8000))
                    bad=[i for i,r in enumerate(measured) if (r["window_p95_db"] or 0)>.75]
                    drift=np.any(use) and np.percentile(abs(first-last)[use],95)>.5
                    recheck=list(range(len(planned))) if drift or any(i in (0,len(planned)-1) for i in bad) else bad
                    clipped=False
                    for i in recheck:
                        label,knobs=planned[i]
                        row=collect(config(m,g,s,on,level,knobs),label,force_long=True)
                        save(row)
                        if row["peak"]>=.98:
                            clipped=True
                            break
                    if clipped:
                        continue
                    save(dict(**config(m,g,s,on,level,center),test="accepted"))
                    print(f"{names[m]} | Gain {g} {modes[s]} | Solo {on} | Level {level} | {len(recheck)} rechecks",flush=True)
                    break
                else:
                    raise RuntimeError(f"Headroom exhausted for {key}")
finally:
    bridge.stdin.close()
    receipt=bridge.stdout.read()
    code=bridge.wait()
    (out/"restore.json").write_text(receipt)
    if code or not receipt or not json.loads(receipt).get("storedVerified") or not json.loads(receipt).get("restored"):
        raise RuntimeError("Core did not verify pedal restoration")
    print(receipt.strip(),flush=True)
