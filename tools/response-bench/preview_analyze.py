import argparse
import csv
import json
from collections import Counter
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

parser=argparse.ArgumentParser()
parser.add_argument("source",type=Path)
parser.add_argument("archive",type=Path)
parser.add_argument("out",type=Path)
parser.add_argument("--partial",action="store_true")
args=parser.parse_args()
out=args.out
out.mkdir(exist_ok=True,parents=True)
manifest=json.loads((args.source/"manifest.json").read_text())
hz=np.array(manifest["frequencies_hz"])
band=(hz>=80)&(hz<=8000)
names,modes=manifest["amp_names"],manifest["mode_names"]
controls=("Bass","Middle","Treble")
groups=("interpolation","endpoint pair","endpoint triple","intermediate pair","intermediate triple")
raw=[]
for line in (args.source/"captures.jsonl").read_text().splitlines():
    try:
        raw.append(json.loads(line))
    except json.JSONDecodeError:
        if not args.partial:
            raise

def cfg(r):
    return tuple(r[k] for k in ("Model","Gain","Switch","Solo"))

def knobs(r):
    return tuple(r[k] for k in controls)

def spectrum(r):
    return np.array(r["bands_dbfs"])

accepted={}
captures={}
noise={}
for r in raw:
    context=cfg(r)
    test=r["test"]
    if test=="accepted":
        accepted[context]=r["Level"]
    elif test=="silence":
        noise[context[0]]=np.maximum(-105,spectrum(r)+15)
    elif r["peak"]<.98:
        captures.setdefault((*context,r["Level"]),{})[test,knobs(r)]=r
expected={(int(m),*ctx) for m,contexts in manifest["contexts"].items() for ctx in contexts}
if not args.partial:
    restore=json.loads((args.source/"restore.json").read_text())
    assert restore["restored"] and restore["storedVerified"]
    assert expected==accepted.keys(),sorted(expected-accepted.keys())
    assert noise.keys()==set(range(len(names)))

def report_csv(name,fields,rows):
    with (out/name).open("w",encoding="utf-8",newline="") as f:
        w=csv.writer(f)
        w.writerow(fields)
        w.writerows(rows)

def rounded(x):
    return round(float(x),4) if np.isfinite(x) else None

def metric(values, p=95, floor=0):
    values=np.asarray(values)
    z=values[np.isfinite(values)]
    return rounded(np.percentile(z,p)) if len(z)>floor else None

archive={key:{} for key in expected}
archived_bases={}
frequency={round(float(f),4):i for i,f in enumerate(hz)}
with (args.archive/"tone-response.csv").open(encoding="utf-8",newline="") as f:
    for r in csv.DictReader(f):
        key=(names.index(r["amp"]),int(r["gain"]),modes.index(r["mode"]),r["solo"]=="True")
        if key not in archive:
            continue
        control=controls.index(r["control"])
        value=int(r["value"])
        bases,level=archived_bases.setdefault(key,(np.full((2,len(hz)),np.nan),int(r["amp_level"])))
        buf=archive[key].setdefault((control,value),np.full((2,len(hz)),np.nan))
        i=frequency[round(float(r["frequency_hz"]),4)]
        for j,channel in enumerate(("left","right")):
            bases[j,i]=float(r[f"midpoint_{channel}_dbfs"])
            if r[f"usable_{channel}"]=="1":
                buf[j,i]=float(r[f"delta_{channel}_db"])

def additive(position,lookup,interpolate,linear_amplitude=False):
    curve=np.zeros((2,len(hz)))
    for i,v in enumerate(position):
        if v==50:
            continue
        anchor=(0 if v<50 else 100) if interpolate else v
        weight=abs(v-50)/50 if interpolate else 1
        sample=lookup[i,anchor]
        if linear_amplitude:
            curve+=20*np.log10((1-weight)+weight*10**(sample/20))
        else:
            curve+=sample*weight
    return curve

cases=[]
curves=[]
refs=[]
for key,level in accepted.items():
    m,g,s,on=key
    samples=captures[(*key,level)]
    plan=manifest["active_plan"] if m else manifest["bypass_plan"]
    assert samples.keys()=={(label,tuple(t)) for label,t in plan}
    first,last=(spectrum(samples[label,(50,50,50)]) for label in ("reference","reference-repeat"))
    base=(first+last)/2
    spread=abs(first-last)
    usable_ref=(np.minimum(first,last)>=noise[m])&(spread<=.75)
    archived_base,archived_level=archived_bases[key]
    baseline_error=np.where(usable_ref,base-archived_base,np.nan)
    ref_error=metric(abs(baseline_error[:,band])) if level==archived_level else None
    refs.append((names[m],g,modes[s],on,level,archived_level,metric(np.where(np.minimum(first,last)>=noise[m],spread,np.nan)[:,band]),ref_error))
    measured={}
    anchors={}
    for (label,position),row in samples.items():
        if label.startswith("reference"):
            continue
        observed=spectrum(row)
        usable=usable_ref&(observed>=noise[m])
        if (row["window_p95_db"] or 0)>.75:
            usable[:]=False
        delta=np.where(usable,observed-base,np.nan)
        measured[position]=(delta,observed,usable)
        if m and label in ("anchor","interpolation"):
            i=next(i for i,v in enumerate(position) if v!=50)
            anchors[i,position[i]]=delta
    for label,position in ((label,tuple(t)) for label,t in plan if not label.startswith("reference")):
        new,observed,valid=measured[position]
        predict=additive(position,archive[key],True)
        amplitude=additive(position,archive[key],True,linear_amplitude=True)
        refit=additive(position,anchors,True) if m else np.full_like(new,np.nan)
        exact=additive(position,anchors,False) if m else np.full_like(new,np.nan)
        use=valid&np.isfinite(predict)
        if m:
            use &= np.isfinite(refit)&np.isfinite(exact)
        error=np.where(use,new-predict,np.nan)
        error_refit=np.where(use,new-refit,np.nan)
        error_exact=np.where(use,new-exact,np.nan)
        model_error= (archived_base+predict-observed) if level==archived_level else np.full_like(new,np.nan)
        room_error=np.where(use,model_error,np.nan)
        corrected_p95=None
        matched_exact_p95=None
        if label=="intermediate pair":
            corner=tuple(50 if v==50 else 0 if v<50 else 100 for v in position)
            residual=measured[corner][0]-additive(corner,anchors,False)
            scale=np.prod([abs(v-50)/50 for v in position if v!=50])
            corrected=exact+residual*scale
            cuse=use&np.isfinite(corrected)
            corrected_p95=metric(np.where(cuse,abs(new-corrected),np.nan)[:,band],floor=59)
            matched_exact_p95=metric(np.where(cuse,abs(new-exact),np.nan)[:,band],floor=59)
        raw_peak=samples[label,position]["peak"]
        below_floor=usable_ref & np.isfinite(predict) & (observed<noise[m])
        bound=np.where(below_floor,np.maximum(base+predict-noise[m],0),np.nan)
        point=error[:,band]
        n=int(np.count_nonzero(np.isfinite(point)))
        offset=metric(point,p=50,floor=59)
        shape=metric(abs(point-offset),floor=59) if offset is not None else None
        record=dict(amp=names[m],gain=g,mode=modes[s],solo=on,amp_level=level,training_level=archived_level,test=label,
                    bass=position[0],middle=position[1],treble=position[2],usable_channel_bins=n,
                    p95_error_db=metric(abs(point),floor=59),median_error_db=metric(abs(point),p=50,floor=59),
                    signed_offset_db=offset,shape_error_p95_db=shape,
                    amplitude_interp_p95_db=metric(np.where(use,abs(new-amplitude),np.nan)[:,band],floor=59),
                    fresh_anchors_p95_db=metric(abs(error_refit[:,band]),floor=59),
                    interaction_p95_db=metric(abs(error_exact[:,band]),floor=59) if "pair" in label or "triple" in label else None,
                    exact_single_minus_linear_p95_db=metric(np.where(use,abs(exact-refit),np.nan)[:,band],floor=59),
                    absolute_output_p95_error_db=metric(abs(room_error[:,band]),floor=59),
                    pair_correction_p95_db=corrected_p95,matched_exact_pair_p95_db=matched_exact_p95,
                    recorded_peak_full_scale=rounded(raw_peak) if raw_peak==0 else float(raw_peak),
                    below_floor_channel_bins=int(np.count_nonzero(below_floor[:,band])),
                    above_floor_prediction_lower_bound_p95_db=metric(bound[:,band],floor=59),
                    below_80_p95_error_db=metric(abs(error[:,hz<80]),floor=7),
                    above_8000_p95_error_db=metric(abs(error[:,hz>8000]),floor=7))
        cases.append(record)
        curves.append((record,base,observed,predict,new,refit,exact,use,error,amplitude))

fields=list(cases[0])
report_csv("case-errors.csv",fields,([r[k] for k in fields] for r in cases))
report_csv("reference-checks.csv",("amp","gain","mode","solo","amp_level","training_level","midpoint_repeat_p95_db",
                                    "archive_midpoint_drift_p95_db"),refs)

def numbers():
    for row,base,observed,predict,new,refit,exact,use,error,amplitude in curves:
        key=[row[k] for k in fields[:10]]
        for i,h in enumerate(hz):
            for ch in range(2):
                yield (*key,rounded(h),"LR"[ch],rounded(base[ch,i]),rounded(observed[ch,i]),rounded(predict[ch,i]),
                       rounded(amplitude[ch,i]),rounded(new[ch,i]),rounded(refit[ch,i]),rounded(exact[ch,i]),rounded(error[ch,i]),int(use[ch,i]))

report_csv("measured-and-predicted.csv",(*fields[:10],"frequency_hz","channel","measured_midpoint_dbfs",
    "measured_setting_dbfs","archive_prediction_delta_db","linear_amplitude_prediction_delta_db","measured_delta_db","fresh_anchor_prediction_delta_db",
    "sum_of_exact_single_knobs_db","error_measured_minus_predicted_db","usable"),numbers())

def group_summary(values):
    relevant=[r for r in values if r["p95_error_db"] is not None]
    arr=np.array([r["p95_error_db"] for r in relevant])
    oracle=[r["interaction_p95_db"] for r in relevant if r["interaction_p95_db"] is not None]
    if not relevant:
        return dict(usable=0,total=len(values),median=None,worst=None,oracle_median=None)
    return dict(usable=len(relevant),total=len(values),median=metric(arr,50),p90=metric(arr,90),
                under_1db=int(np.count_nonzero(arr<=1)),under_3db=int(np.count_nonzero(arr<=3)),
                worst=max(relevant,key=lambda r:r["p95_error_db"]),oracle_median=metric(oracle,50),
                amplitude_median=metric([r["amplitude_interp_p95_db"] for r in relevant],50),
                shape_median=metric([r["shape_error_p95_db"] for r in relevant],50),
                fresh_median=metric([r["fresh_anchors_p95_db"] for r in relevant if r["fresh_anchors_p95_db"] is not None],50),
                absolute_median=metric([r["absolute_output_p95_error_db"] for r in relevant if r["absolute_output_p95_error_db"] is not None],50))

active=[r for r in cases if r["amp"]!=names[0]]
overall={group:group_summary([r for r in active if r["test"]==group]) for group in ("anchor",*groups)}
amp_results={name:{group:group_summary([r for r in active if r["amp"]==name and r["test"]==group]) for group in groups} for name in names[1:] if any(r["amp"]==name for r in active)}
context_results={}
for g,s,on in manifest["contexts"]["1"]:
    population=[r for r in active if (r["gain"],r["mode"],r["solo"])==(g,modes[s],on)]
    context_results[f"{g} {modes[s]} Solo {'on' if on else 'off'}"]={group:group_summary([r for r in population if r["test"]==group]) for group in groups}
metadata=dict(contexts=len(accepted),expected=len(expected),capture_rows=sum(r["test"]!="accepted" for r in raw),
  clipped_captures=sum((r.get("peak") or 0)>=.98 for r in raw),levels=dict(Counter(accepted.values())),
  unstable_selected=sum((row["window_p95_db"] or 0)>.75 for key,l in accepted.items() for row in captures[(*key,l)].values()),
  reference_repeat_worst=max((r[-2] for r in refs if r[-2] is not None),default=None),
  archive_reference_drift_worst=max((r[-1] for r in refs if r[-1] is not None),default=None),
  overall=overall,by_amp=amp_results,by_context=context_results,
  pair_correction=dict(
      usable=sum(r["pair_correction_p95_db"] is not None for r in active),
      median=metric([r["pair_correction_p95_db"] for r in active if r["pair_correction_p95_db"] is not None],50),
      exact_median=metric([r["matched_exact_pair_p95_db"] for r in active if r["matched_exact_pair_p95_db"] is not None],50)),
  digital_zero_cases=[r for r in active if r["recorded_peak_full_scale"]==0 and r["test"] in groups],
  no_comparison_cases=[r for r in active if r["p95_error_db"] is None and r["test"] in groups])
(out/"summary.json").write_text(json.dumps(metadata,indent=2),encoding="utf-8")
print("Contexts",len(accepted),"/",len(expected),metadata["levels"],"clips",metadata["clipped_captures"],"unstable",metadata["unstable_selected"])
for group,values in overall.items():
    print(group,values)

if amp_results:
    measured_names=list(amp_results)
    heat=np.array([[amp_results[a][g]["median"] if amp_results[a][g]["median"] is not None else np.nan
                    for g in groups] for a in measured_names])
    fig,ax=plt.subplots(figsize=(10,7),layout="constrained")
    fig.suptitle("Tone preview error by amp and setting type",fontsize=19,fontweight="bold")
    im=ax.imshow(heat,aspect="auto",cmap="viridis")
    ax.set_yticks(range(len(measured_names)),measured_names)
    ax.set_xticks(range(len(groups)),["Single knob\n25 or 75","Two knobs\n0 or 100","Three knobs\n0 or 100",
                                                    "Two knobs\n25 or 75","Three knobs\n25 or 75"])
    for i,j in np.ndindex(heat.shape):
        v=heat[i,j]
        if np.isfinite(v):
            ax.text(j,i,f"{v:.1f}",ha="center",va="center",color="white" if v<np.nanmax(heat)*.58 else "#171820")
    fig.colorbar(im,ax=ax,label="Median case error (dB), 80 Hz to 8 kHz")
    fig.savefig(out/"preview-error-overview.png",dpi=150)
    plt.close(fig)

if not args.partial:
    fig,axes=plt.subplots(3,2,figsize=(13,10),layout="constrained",sharex=True)
    fig.suptitle("Measured tone changes versus the additive preview",fontsize=20,fontweight="bold")
    requested=[(group,overall[group]["worst"]) for group in groups]
    representative=[r for r in active if r["test"]=="intermediate triple" and r["p95_error_db"] is not None]
    representative=sorted(representative,key=lambda r:r["p95_error_db"])
    requested.append(("median intermediate triple",representative[len(representative)//2]))
    for ax,(name,r) in zip(axes.flat,requested):
        row,base,observed,prediction,measured,refit,exact,use,err,amplitude=next(item for item in curves if item[0]==r)
        ax.set_title(f"{r['amp']} · {name}\n{r['bass']}/{r['middle']}/{r['treble']} · Gain {r['gain']} {r['mode']} · Solo {'on' if r['solo'] else 'off'}",
                     loc="left",fontsize=11,fontweight="bold")
        ax.set_xscale("log")
        ax.set_xlim(hz[0],hz[-1])
        ax.set_xticks([30,100,300,1000,3000,10000],["30","100","300","1k","3k","10k"])
        ax.axhline(0,color="#999",lw=.6)
        ax.grid(alpha=.2)
        ax.plot(hz,np.where(use,measured,np.nan)[0],color="#116ba0",lw=2,label="Measured")
        ax.plot(hz,np.where(use,prediction,np.nan)[0],"--",color="#ab451b",lw=1.8,label="Preview")
        if "pair" in r["test"] or "triple" in r["test"]:
            ax.plot(hz,np.where(use,exact,np.nan)[0],":",color="#287b45",lw=2,label="Measured single-knob curves added")
        ax.spines[["top","right"]].set_visible(False)
    for ax in axes[-1]:
        ax.set_xlabel("Frequency (Hz)")
    fig.supylabel("Change from all-50 (dB)")
    handles,labels=axes[-1,0].get_legend_handles_labels()
    fig.legend(handles,labels,loc="outside lower center",ncols=3,frameon=False)
    fig.savefig(out/"preview-examples.png",dpi=140)
    plt.close(fig)
