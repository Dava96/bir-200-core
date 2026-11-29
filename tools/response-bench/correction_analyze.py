import argparse
import csv
import json
from collections import Counter
from itertools import combinations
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
meta=json.loads((args.source/"manifest.json").read_text())
names,modes=meta["amp_names"],meta["mode_names"]
hz=np.array(meta["frequencies_hz"])
freq_index={round(float(f),4):i for i,f in enumerate(hz)}
audio_band=(hz>=80)&(hz<=8000)
knob_names=("Bass","Middle","Treble")
methods=("sparse","dense","pair","three_way")
center=(50,50,50)
expected={(int(m),*cfg) for m,contexts in meta["contexts"].items() for cfg in contexts}
plan={(test,tuple(q)) for test,q in meta["active_plan"]}
bypass_plan={(test,tuple(q)) for test,q in meta["bypass_plan"]}
test_positions={q for test,q in plan if test.startswith("held-out")}
fit_positions={q for test,q in plan if test.startswith("fit")}
assert len(test_positions)==9 and len(fit_positions)==20 and not test_positions&fit_positions

def ctx(row):
    return tuple(row[k] for k in ("Model","Gain","Switch","Solo"))

def knobs(row):
    return tuple(row[k] for k in knob_names)

def write_csv(name,head,rows):
    with (out/name).open("w",newline="",encoding="utf-8") as f:
        writer=csv.writer(f)
        writer.writerow(head)
        writer.writerows(rows)

def get_num(x):
    return round(float(x),4) if np.isfinite(x) else None

def quantile(x,p=95,min_count=1):
    x=np.asarray(x)
    x=x[np.isfinite(x)]
    return get_num(np.percentile(x,p)) if len(x)>=min_count else None

def array():
    return np.full((2,len(hz)),np.nan)

def spectrum(r):
    return np.array(r["bands_dbfs"])

archive={}
archive_levels={}
with (args.archive/"measured-and-predicted.csv").open(encoding="utf-8",newline="") as f:
    for row in csv.DictReader(f):
        position=tuple(int(row[k]) for k in ("bass","middle","treble"))
        assert position not in test_positions
        key=(names.index(row["amp"]),int(row["gain"]),modes.index(row["mode"]),row["solo"]=="True")
        if key[0]==0 or row["test"] not in ("anchor","interpolation"):
            continue
        control=next(i for i,x in enumerate(position) if x!=50)
        curves=archive.setdefault(key,{(i,50):np.zeros((2,len(hz))) for i in range(3)})
        buf=curves.setdefault((control,position[control]),array())
        archive_levels[key]=int(row["amp_level"])
        if row["usable"]=="1":
            i=freq_index[round(float(row["frequency_hz"]),4)]
            buf[0 if row["channel"]=="L" else 1,i]=float(row["measured_delta_db"])
assert set(archive)=={key for key in expected if key[0]!=0}

def single_curve(q,source,steps):
    total=np.zeros((2,len(hz)))
    for i,x in enumerate(q):
        if x==50:
            continue
        left,right=next((l,r) for l,r in zip(steps,steps[1:]) if l<=x<=r)
        if x in (left,right):
            total+=source[i,x]
        else:
            blend=(x-left)/(right-left)
            total+=source[i,left]*(1-blend)+source[i,right]*blend
    return total

def active_pairs(q):
    for i,j in combinations(range(3),2):
        if q[i]==50 or q[j]==50:
            continue
        corner=tuple((0 if q[k]<50 else 100) if k in (i,j) else 50 for k in range(3))
        yield corner,abs(q[i]-50)*abs(q[j]-50)/2500

def pair_correction(q,coefficients):
    parts=list(active_pairs(q))
    result=np.zeros((2,len(hz)))
    support=np.ones_like(result,dtype=bool)
    for corner,weight in parts:
        coeff=coefficients[corner]
        support &= np.isfinite(coeff)
        result += weight*np.nan_to_num(coeff,nan=0)
    return result,support

raw=[]
for line in (args.source/"captures.jsonl").read_text().splitlines():
    try:
        raw.append(json.loads(line))
    except json.JSONDecodeError:
        if not args.partial:
            raise
accepted={}
captures={}
noise={}
for row in raw:
    label=row["test"]
    if label=="accepted":
        accepted[ctx(row)]=row["Level"]
    elif label=="silence":
        noise[row["Model"]]=np.maximum(-105,spectrum(row)+15)
    elif row["peak"]<.98:
        captures.setdefault((*ctx(row),row["Level"]),{})[label,knobs(row)]=row
if not args.partial:
    receipt=json.loads((args.source/"restore.json").read_text())
    assert receipt["restored"] and receipt["storedVerified"]
    assert expected==accepted.keys(),sorted(expected-accepted.keys())

cases=[]
plot_data=[]
training=[]
references=[]
bypass_delta=0.0
for key,level in accepted.items():
    m,g,s,on=key
    rows=captures[(*key,level)]
    assert rows.keys()==(plan if m else bypass_plan)
    first,last=(spectrum(rows[label,center]) for label in ("reference","reference-repeat"))
    base=(first+last)/2
    repeat_error=abs(first-last)
    valid_base=(np.minimum(first,last)>=noise[m])&(repeat_error<=.75)
    references.append((names[m],g,modes[s],on,level,archive_levels.get(key),
                       quantile(np.where(np.minimum(first,last)>=noise[m],repeat_error,np.nan)[:,audio_band])))
    actual={}
    for (label,q),row in rows.items():
        data=spectrum(row)
        use=valid_base&(data>=noise[m])
        if (row["window_p95_db"] or 0)>.75:
            use[:]=False
        actual[label,q]=np.where(use,data-base,np.nan)
    if not m:
        bypass_delta=max(float(np.nanmax(abs(v))) for (label,q),v in actual.items() if label.startswith("held-out"))
        continue
    singles=archive[key]
    pair_coeff={}
    triple_coeff={}
    for label,q in sorted(plan):
        if label=="fit pair":
            pair_coeff[q]=actual[label,q]-single_curve(q,singles,(0,25,50,75,100))
            training.append((key,level,label,q,pair_coeff[q]))
    for label,q in sorted(plan):
        if label=="fit triple":
            pair,support=pair_correction(q,pair_coeff)
            resid=actual[label,q]-single_curve(q,singles,(0,25,50,75,100))-pair
            triple_coeff[q]=np.where(support,resid,np.nan)
            training.append((key,level,label,q,triple_coeff[q]))
    for label,q in sorted(plan):
        if not label.startswith("held-out"):
            continue
        assert q not in pair_coeff and q not in triple_coeff
        measured=actual[label,q]
        sparse=single_curve(q,singles,(0,50,100))
        dense=single_curve(q,singles,(0,25,50,75,100))
        dense=np.where(np.isfinite(dense),dense,sparse)
        adjustment,pair_supported=pair_correction(q,pair_coeff)
        pair=dense+adjustment
        three=pair.copy()
        three_supported=np.zeros_like(pair_supported)
        if all(v!=50 for v in q):
            corner=tuple(0 if v<50 else 100 for v in q)
            coefficient=triple_coeff[corner]
            three_supported=np.isfinite(coefficient)
            weight=np.prod([abs(v-50)/50 for v in q])
            three+=weight*np.nan_to_num(coefficient,nan=0)
        curves=(sparse,dense,pair,three)
        use=np.isfinite(measured)&np.isfinite(sparse)&np.isfinite(dense)
        use_band=use[:,audio_band]
        n=int(use_band.sum())
        record=dict(amp=names[m],gain=g,mode=modes[s],solo=on,amp_level=level,archive_amp_level=archive_levels[key],
                    test=label,bass=q[0],middle=q[1],treble=q[2],valid_channel_bins=n,
                    pair_support_percent=get_num(100*np.mean(pair_supported[:,audio_band][use_band])) if n else None,
                    three_way_support_percent=get_num(100*np.mean(three_supported[:,audio_band][use_band])) if n and label.endswith("triple") else None,
                    peak_full_scale=rows[label,q]["peak"])
        for model,prediction in zip(methods,curves):
            error=np.where(use,measured-prediction,np.nan)
            offset=quantile(error[:,audio_band],50,min_count=60)
            record[f"{model}_p95_db"]=quantile(abs(error[:,audio_band]),min_count=60)
            record[f"{model}_shape_p95_db"]=quantile(abs(error[:,audio_band]-offset),min_count=60) if offset is not None else None
            record[f"{model}_lower_band_p95_db"]=quantile(abs(error[:,hz<80]),min_count=8)
            record[f"{model}_upper_band_p95_db"]=quantile(abs(error[:,hz>8000]),min_count=8)
        cases.append(record)
        plot_data.append((record,base,measured,curves,use))

assert cases
fields=list(cases[0])
write_csv("held-out-errors.csv",fields,([r[k] for k in fields] for r in cases))
ctx_fields=("amp","gain","mode","solo","amp_level","archive_amp_level","reference_repeat_p95_db")
write_csv("reference-checks.csv",ctx_fields,references)

def coefficients():
    for (m,g,s,on),level,label,q,a in training:
        for i,f in enumerate(hz):
            yield (names[m],g,modes[s],on,level,label,*q,get_num(f),get_num(a[0,i]),get_num(a[1,i]))
write_csv("calibration-corrections.csv",("amp","gain","mode","solo","amp_level","fit","bass","middle","treble",
                                      "frequency_hz","correction_left_db","correction_right_db"),coefficients())

def heldout_points():
    for r,base,observed,predictions,use in plot_data:
        for i,f in enumerate(hz):
            for j,ch in enumerate(("L","R")):
                yield (*(r[k] for k in fields[:10]),get_num(f),ch,get_num(base[j,i]),get_num(observed[j,i]),
                       *(get_num(a[j,i]) for a in predictions),int(use[j,i]))

write_csv("held-out-frequency-curves.csv",(*fields[:10],"frequency_hz","channel","midpoint_dbfs",
         "measured_delta_db","sparse_delta_db","dense_delta_db","pair_corrected_delta_db","three_way_delta_db","usable"),heldout_points())

def stats(values):
    scored=[r for r in values if r["valid_channel_bins"]>=60]
    if not scored:
        return dict(tested=len(values),scored=0)
    comparisons={}
    for model in methods:
        field=f"{model}_p95_db"
        scores=np.array([r[field] for r in scored])
        comparisons[model]=dict(median=quantile(scores,50),p90=quantile(scores,90),
            under_1db=int(np.count_nonzero(scores<=1)),under_3db=int(np.count_nonzero(scores<=3)),
            worst=max(scored,key=lambda r:r[field]))
    return dict(tested=len(values),scored=len(scored),models=comparisons,
        pairs_improved=sum(r["pair_p95_db"]<r["dense_p95_db"] for r in scored),
        pairs_improved_by_half_db=sum(r["pair_p95_db"]<=r["dense_p95_db"]-.5 for r in scored),
        pairs_worse_by_half_db=sum(r["pair_p95_db"]>=r["dense_p95_db"]+.5 for r in scored),
        three_way_improved_by_half_db=sum(r["three_way_p95_db"]<=r["pair_p95_db"]-.5 for r in scored),
        three_way_worse_by_half_db=sum(r["three_way_p95_db"]>=r["pair_p95_db"]+.5 for r in scored),
        smallest_pair_support=min(r["pair_support_percent"] for r in scored),
        median_three_way_support=quantile([r["three_way_support_percent"] for r in scored if r["three_way_support_percent"] is not None],50))

overall={label:stats([r for r in cases if r["test"]==label]) for label in ("held-out pair","held-out triple")}
by_amp={name:{label:stats([r for r in cases if r["test"]==label and r["amp"]==name])
              for label in overall} for name in names[1:] if any(r["amp"]==name for r in cases)}
by_context={f"{gain} {modes[s]} Solo {'on' if on else 'off'}":
    {label:stats([r for r in cases if (r["gain"],r["mode"],r["solo"],r["test"])==(gain,modes[s],on,label)])
     for label in overall} for gain,s,on in meta["contexts"]["1"]}
summary=dict(contexts=len(accepted),expected=len(expected),levels=dict(Counter(accepted.values())),
    training_states=len(training),unusable_calibration_states=sum(not np.any(np.isfinite(data[:,audio_band])) for *_,data in training),
    raw_captures=sum(row["test"]!="accepted" for row in raw),near_clipping=sum((row.get("peak") or 0)>=.98 for row in raw),
    unstable_selected=sum((row["window_p95_db"] or 0)>.75 for key,l in accepted.items() for row in captures[(*key,l)].values()),
    reference_repeat_max=max(r[-1] for r in references if r[-1] is not None),bypass_max_delta_db=get_num(bypass_delta),
    overall=overall,by_amp=by_amp,by_context=by_context,
    unscored_cases=[r for r in cases if r["valid_channel_bins"]<60])
(out/"summary.json").write_text(json.dumps(summary,indent=2),encoding="utf-8")
print("Contexts",len(accepted),"/",len(expected),"near clipping",summary["near_clipping"])
for label,g in overall.items():
    if g["scored"]:
        print(label,g["scored"],[(m,g["models"][m]["median"],g["models"][m]["p90"]) for m in methods],
              "pairs +/-0.5",g["pairs_improved_by_half_db"],g["pairs_worse_by_half_db"],
              "three-way +/-0.5",g["three_way_improved_by_half_db"],g["three_way_worse_by_half_db"])

if not args.partial:
    labels=("0/50/100\nadditive","Five-point\nadditive","Pair\ncorrection","Pair + three-way\ncorrection")
    fig,axes=plt.subplots(1,2,figsize=(12,6),layout="constrained",sharey=True)
    fig.suptitle("Preview accuracy on unseen knob combinations",fontsize=21,fontweight="bold")
    amps=list(by_amp)
    max_color=max(by_amp[name][group]["models"][model]["median"] for name in amps for group in overall for model in methods)
    for ax,group,title in zip(axes,overall,("Two knobs moved","Three knobs moved")):
        matrix=np.array([[by_amp[a][group]["models"][model]["median"] for model in methods] for a in amps])
        im=ax.imshow(matrix,aspect="auto",vmin=0,vmax=max_color,cmap="viridis")
        ax.set_title(title,fontweight="bold")
        ax.set_xticks(range(4),labels)
        ax.set_yticks(range(len(amps)),amps)
        for i,j in np.ndindex(matrix.shape):
            val=matrix[i,j]
            ax.text(j,i,f"{val:.2f}",ha="center",va="center",color="white" if val<.55*max_color else "#142017")
        ax.tick_params(length=0)
    fig.colorbar(im,ax=axes,label="Median case error (dB)")
    fig.savefig(out/"corrected-preview-overview.png",dpi=150)
    plt.close(fig)

    triples=[r for r in cases if r["test"].endswith("triple") and r["valid_channel_bins"]>=60]
    pairs=[r for r in cases if r["test"].endswith("pair") and r["valid_channel_bins"]>=60]
    examples=[
        ("Pair correction helps most",max(pairs,key=lambda r:r["dense_p95_db"]-r["pair_p95_db"])),
        ("Pair correction worsens most",max(pairs,key=lambda r:r["pair_p95_db"]-r["dense_p95_db"])),
        ("Three-way term helps most",max(triples,key=lambda r:r["pair_p95_db"]-r["three_way_p95_db"])),
        ("Three-way term worsens most",max(triples,key=lambda r:r["three_way_p95_db"]-r["pair_p95_db"]))]
    fig,axes=plt.subplots(2,2,figsize=(12,8),layout="constrained",sharex=True)
    fig.suptitle("Measured curves and corrected predictions",fontsize=20,fontweight="bold")
    for ax,(name,r) in zip(axes.flat,examples):
        _,base,measured,curves,use=next(t for t in plot_data if t[0] is r)
        ax.set_title(f"{name} · {r['amp']}\n{r['bass']}/{r['middle']}/{r['treble']} · Gain {r['gain']} {r['mode']} · Solo {'on' if r['solo'] else 'off'}",
                     loc="left",fontsize=10,fontweight="bold")
        ax.set_xscale("log")
        ax.set_xlim(hz[0],hz[-1])
        ax.set_xticks([30,100,300,1000,3000,10000],["30","100","300","1k","3k","10k"])
        ax.axhline(0,color="#888",lw=.7)
        ax.grid(alpha=.2)
        ax.plot(hz,np.where(use,measured,np.nan)[0],c="#176997",lw=2,label="Measured")
        for idx,color,style,label in [(1,"#a34b1c","--","Five-point additive"),(2,"#14694f","-.","Pair correction"),
                                      (3,"#713a9d",":","Pair + three-way correction")]:
            if idx!=3 or r["test"].endswith("triple"):
                ax.plot(hz,np.where(use,curves[idx],np.nan)[0],style,c=color,lw=1.7,label=label)
        ax.spines[["top","right"]].set_visible(False)
    for ax in axes[-1]:
        ax.set_xlabel("Frequency (Hz)")
    fig.supylabel("Change from all-50 (dB)")
    handles,labels=axes[-1,0].get_legend_handles_labels()
    fig.legend(handles,labels,loc="outside lower center",ncols=4,frameon=False)
    fig.savefig(out/"corrected-preview-examples.png",dpi=145)
    plt.close(fig)
