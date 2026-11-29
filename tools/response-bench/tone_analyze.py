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
parser.add_argument("output",type=Path)
parser.add_argument("--partial",action="store_true")
parser.add_argument("--checks",type=Path)
args=parser.parse_args()
out=args.output
out.mkdir(exist_ok=True,parents=True)
manifest=json.loads((args.source/"manifest.json").read_text())
hz=np.array(manifest["frequencies_hz"])
names,modes=manifest["models"],manifest["modes"]
raw=[]
for line in (args.source/"captures.jsonl").read_text().splitlines():
    try:
        raw.append(json.loads(line))
    except json.JSONDecodeError:
        if not args.partial:
            raise

controls=("Bass","Middle","Treble")
factors=("Gain","Gain switch","Solo")
levels={}
noise={}
required={(on,c,v) for on in (False,True) for c in controls for v in (0,100)}
required.update((on,c,50) for on in (False,True) for c in ("reference","reference-repeat"))
for r in raw:
    m,g,s,l,on,c,v=(r[k] for k in ("Model","Gain","Switch","Level","Solo","control","value"))
    if c=="silence":
        noise[m]=np.maximum(-105,np.array(r["bands_dbfs"])+15)
    elif r["peak"]<.98:
        levels.setdefault((m,g,s,l),{})[on,c,v]=r
selected={}
for (m,g,s,l),rows in sorted(levels.items()):
    if rows.keys()==required:
        selected[m,g,s]=(l,rows)
expected={(m,g,s) for m in manifest["selected_models"]
          for g in ([manifest["gains"][0]] if m==0 else ([0]+manifest["gains"] if m==11 else manifest["gains"]))
          for s in range(3)}
if args.partial:
    print("Progress",len(selected),"/",len(expected),"complete paired contexts")
else:
    restore=json.loads((args.source/"restore.json").read_text())
    assert restore["restored"] and restore["storedVerified"]
    assert expected==selected.keys(),sorted(expected-selected.keys())
    assert noise.keys()==set(manifest["selected_models"])

checks=[]
if args.checks:
    assert json.loads((args.checks/"start.json").read_text())==json.loads((args.source/"start.json").read_text())
    restore=json.loads((args.checks/"restore.json").read_text())
    assert restore["restored"] and restore["storedVerified"]
    checks=[json.loads(line) for line in (args.checks/"captures.jsonl").read_text().splitlines()]
    for row in checks:
        if row["capture_pass"]!="window-recheck" or row["peak"]>=.98 or (row["repeat_window_p95_db"] or 0)>.75:
            continue
        m,g,s,l,on,c,v=(row[k] for k in ("Model","Gain","Switch","Level","Solo","control","value"))
        if (m,g,s) in selected and selected[m,g,s][0]==l:
            selected[m,g,s][1][on,c,v]=row

def num(x,digits=4):
    return round(float(x),digits) if np.isfinite(x) else None

def pct(values):
    return num(np.percentile(values,95)) if len(values) else None

def write(name,header,rows):
    with (out/name).open("w",newline="",encoding="utf-8") as f:
        w=csv.writer(f)
        w.writerow(header)
        w.writerows(rows)

def spectrum(r):
    return np.array(r["bands_dbfs"])

audio_band=(hz>=80)&(hz<=8000)
references={}
responses={}
contexts=[]
for (m,g,s),(l,rows) in selected.items():
    for on in (False,True):
        first=spectrum(rows[on,"reference",50])
        repeat=spectrum(rows[on,"reference-repeat",50])
        base=(first+repeat)/2
        steady=abs(first-repeat)
        above=np.minimum(first,repeat)>=noise[m]
        usable=above&(steady<=.75)
        contexts.append((names[m],g,modes[s],l,on,np.count_nonzero(usable[:,audio_band]),
                         pct(steady[:,audio_band][above[:,audio_band]]),
                         max(rows[on,c,v]["peak"] for solo,c,v in required if solo==on)))
        references[m,g,s,on]=(l,base,steady)
        for c in controls:
            for v in (0,100):
                row=rows[on,c,v]
                band=spectrum(row)
                valid=usable&(band>=noise[m])
                quality=row["repeat_window_p95_db"]
                if quality is not None and quality>.75:
                    valid[:]=False
                delta=band-base
                responses[m,g,s,on,c,v]=(np.where(valid,delta,np.nan),band,delta)

write("contexts.csv",("amp","gain","mode","amp_level","solo","usable_midpoint_channel_bins_80to8000",
                     "midpoint_repeat_p95_db","maximum_peak_full_scale"),contexts)

def spectrum_rows():
    for (m,g,s,on,c,v),(valid,band,delta) in responses.items():
        l,base,err=references[m,g,s,on]
        for i,f in enumerate(hz):
            yield (names[m],g,modes[s],l,on,c,v,num(f),*base[:,i].round(4),*band[:,i].round(4),
                   *delta[:,i].round(4),*err[:,i].round(4),*map(int,np.isfinite(valid[:,i])))

write("tone-response.csv",("amp","gain","mode","amp_level","solo","control","value","frequency_hz",
    "midpoint_left_dbfs","midpoint_right_dbfs","setting_left_dbfs","setting_right_dbfs","delta_left_db","delta_right_db",
    "midpoint_repeat_error_left_db","midpoint_repeat_error_right_db","usable_left","usable_right"),spectrum_rows())

comparisons=[]
maxima={}
for key,(change,*_) in responses.items():
    m,g,s,on,c,v=key
    for factor,ref in zip(factors,((m,20,s,on,c,v),(m,g,0,on,c,v),(m,g,s,False,c,v))):
        if key==ref or ref not in responses:
            continue
        _,rg,rs,ro,*_=ref
        level=references[key[:4]][0]
        reflevel=references[ref[:4]][0]
        diff=change-responses[ref][0]
        b=diff[:,audio_band]
        count=int(np.count_nonzero(np.isfinite(b)))
        if count>=60:
            finite=b[np.isfinite(b)]
            center=np.median(finite)
            mag=pct(abs(finite))
            shape=pct(abs(finite-center))
            index=np.unravel_index(np.nanargmax(abs(np.where(audio_band,diff,np.nan))),diff.shape)
            f,d=num(hz[index[1]]),num(diff[index])
        else:
            center=mag=shape=f=d=None
        low_bins=diff[:,hz<80]
        low_bins=low_bins[np.isfinite(low_bins)]
        high_bins=diff[:,hz>8000]
        high_bins=high_bins[np.isfinite(high_bins)]
        record=dict(factor=factor,amp=names[m],control=c,value=v,gain=g,mode=modes[s],solo=on,level=level,
                    ref_gain=rg,ref_mode=modes[rs],ref_solo=ro,ref_level=reflevel,n=count,
                    offset_db=num(center) if center is not None else None,p95_db=mag,shape_p95_db=shape,
                    largest_bin_hz=f,largest_bin_db=d,
                    below_80_n=len(low_bins),below_80_p95_db=pct(abs(low_bins)) if len(low_bins)>=8 else None,
                    above_8000_n=len(high_bins),above_8000_p95_db=pct(abs(high_bins)) if len(high_bins)>=8 else None)
        comparisons.append(record)
        k=(names[m],c,factor)
        if mag is not None and g!=0 and (k not in maxima or mag>maxima[k]["p95_db"]):
            maxima[k]=record
fields=("factor","amp","control","value","gain","mode","solo","level","ref_gain","ref_mode","ref_solo","ref_level",
        "n","offset_db","p95_db","shape_p95_db","largest_bin_hz","largest_bin_db","below_80_n","below_80_p95_db","above_8000_n","above_8000_p95_db")
for file,rows in (("condition-comparisons.csv",comparisons),("largest-interactions.csv",maxima.values())):
    write(file,fields,([r[k] for k in fields] for r in rows))

compare_levels={}
for row in checks:
    if row["capture_pass"]=="headroom-level":
        m,g,s,l,on,c,v=(row[k] for k in ("Model","Gain","Switch","Level","Solo","control","value"))
        compare_levels.setdefault((m,g,s,l),{})[on,c,v]=row
level_results=[]
for (m,g,s,l),rows in compare_levels.items():
    for on in (False,True):
        first=spectrum(rows[on,"reference",50])
        repeat=spectrum(rows[on,"reference-repeat",50])
        averaged=(first+repeat)/2
        valid_base=(np.minimum(first,repeat)>=noise[m]) & (abs(first-repeat)<=.75)
        for c in controls:
            for v in (0,100):
                row=rows[on,c,v]
                measured=spectrum(row)
                valid=valid_base & (measured>=noise[m])
                if max(row["peak"],rows[on,"reference",50]["peak"],rows[on,"reference-repeat",50]["peak"])>=.98:
                    valid[:]=False
                if (row["repeat_window_p95_db"] or 0)>.75:
                    valid[:]=False
                delta=(np.where(valid,measured-averaged,np.nan)-responses[m,g,s,on,c,v][0])[:,audio_band]
                y=delta[np.isfinite(delta)]
                level_results.append((names[m],g,modes[s],on,c,v,references[m,g,s,on][0],l,len(y),
                                      pct(abs(y)) if len(y)>=60 else None))
if level_results:
    write("headroom-control.csv",("amp","gain","mode","solo","control","value","primary_level","check_level",
                                  "valid_channel_bins_80to8000","p95_change_in_knob_response_db"),level_results)

summary={}
for factor in factors:
    group=[r for r in comparisons if r["factor"]==factor and r["p95_db"] is not None and r["gain"]!=0 and r["amp"]!="THRU"]
    same=[r for r in group if r["level"]==r["ref_level"]]
    summary[factor]=dict(usable=len(group),same_level=len(same),above_1db=sum(r["p95_db"]>1 for r in group),
        peak=max(group,key=lambda r:r["p95_db"],default=None),
        peak_same_level=max(same,key=lambda r:r["p95_db"],default=None))
summary["headroom_levels"]=dict(Counter(l for l,_ in selected.values()))
summary["headroom_check_max_p95"]=max((r[-1] for r in level_results if r[-1] is not None),default=None)
summary["headroom_check_usable"]=sum(r[-1] is not None for r in level_results)
summary["raw_count"]=len(raw)
summary["checks_count"]=len(checks)
summary["selected_unstable"]=sum((row["repeat_window_p95_db"] or 0)>.75 for _,rows in selected.values() for row in rows.values())
summary["clipped_count"]=sum(r["peak"]>=.98 for r in raw)
summary["unstable_windows"]=sum(r["repeat_window_p95_db"] is not None and r["repeat_window_p95_db"]>.75 for r in raw)
summary["neutral_repeat_max_p95"]=max((row[-2] for row in contexts if row[-2] is not None),default=None)
summary["reference_passes"]=len(contexts)
summary["thru_max_p95"]=max((r["p95_db"] for r in comparisons if r["amp"]=="THRU" and r["p95_db"] is not None),default=None)
(out/"summary.json").write_text(json.dumps(summary,indent=2),encoding="utf-8")
for key,val in summary.items():
    if key in factors:
        r=val["peak_same_level"]
        print(key,val["usable"],val["same_level"],val["above_1db"],r)
    else:
        print(key,val)

shown=[name for name in names[1:] if any(key[0]==name for key in maxima)]
if shown:
    mats=[np.array([[maxima.get((name,c,f),{}).get("p95_db",np.nan) for c in controls] for name in shown]) for f in factors]
    vmax=max(1,max(np.nanmax(mat) for mat in mats if np.any(np.isfinite(mat))))
    fig,axs=plt.subplots(1,3,figsize=(12,7),layout="constrained",sharey=True)
    fig.suptitle("How much each amp changes its tone controls",fontsize=20,fontweight="bold")
    for ax,mat,title in zip(axs,mats,("Gain knob","Gain switch","Solo")):
        image=ax.imshow(mat,aspect="auto",vmin=0,vmax=vmax,cmap="viridis")
        ax.set_title(title,fontweight="bold")
        ax.set_xticks(range(3),controls)
        ax.set_yticks(range(len(shown)),shown)
        for i,j in np.ndindex(mat.shape):
            value=mat[i,j]
            if np.isfinite(value):
                ax.text(j,i,f"{value:.1f}",ha="center",va="center",fontsize=10,
                        color="white" if value<.57*vmax else "#101820")
        ax.tick_params(length=0)
    fig.colorbar(image,ax=axs,shrink=.87,label="Largest 95th-percentile difference (dB)")
    fig.savefig(out/"tone-interactions.png",dpi=150)
    plt.close(fig)

if not args.partial:
    plots=out/"curves"
    plots.mkdir(exist_ok=True)
    for m,name in enumerate(names[1:],start=1):
        for c in controls:
            fig,axs=plt.subplots(3,3,figsize=(11,8),sharex=True,sharey=True,layout="constrained")
            fig.suptitle(f"{name} · {c}",fontsize=22,fontweight="bold")
            for j,g in enumerate(manifest["gains"]):
                for s,mode in enumerate(modes):
                    ax=axs[j,s]
                    level=selected[m,g,s][0]
                    ax.set_title(f"Gain {g} · {mode} · Level {level}",loc="left",fontsize=10,fontweight="bold")
                    ax.set_xscale("log")
                    ax.set_xlim(hz[0],hz[-1])
                    ax.set_xticks([30,100,300,1000,3000,10000],["30","100","300","1k","3k","10k"])
                    ax.axhline(0,color="#888",lw=.7)
                    ax.grid(alpha=.2)
                    for on,color in [(False,"#1b70a5"),(True,"#ac421b")]:
                        for v,style in [(0,"--"),(100,"-")]:
                            ax.plot(hz,responses[m,g,s,on,c,v][0][0],ls=style,c=color,lw=1.5)
                    ax.spines[["top","right"]].set_visible(False)
            for ax in axs[-1]:
                ax.set_xlabel("Frequency (Hz)")
            fig.supylabel("Control change relative to 50 (dB)")
            handles=[plt.Line2D([],[],color=color,ls=ls,label=label) for color,ls,label in
                     (("#1b70a5","-","Solo off"),("#ac421b","-","Solo on"),("#444","--","0"),("#444","-","100"))]
            fig.legend(handles=handles,loc="outside lower center",ncols=4,frameon=False)
            fig.savefig(plots/f"{m:02d}-{c.lower()}.png",dpi=120)
            plt.close(fig)
