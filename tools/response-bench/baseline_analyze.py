import argparse
import csv
import json
import math
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

parser = argparse.ArgumentParser()
parser.add_argument("captures", type=Path)
parser.add_argument("output", type=Path)
args = parser.parse_args()
out = args.output
out.mkdir(parents=True, exist_ok=True)
manifest = json.loads((args.captures/"manifest.json").read_text())
hz = np.array(manifest["frequencies_hz"])
input_dbfs = np.array(manifest["input_dbfs"])
rows = []
for line in (args.captures/"captures.jsonl").read_text().splitlines():
    try:
        rows.append(json.loads(line))
    except json.JSONDecodeError:
        continue
models = manifest["model_names"]
modes = manifest["switch_names"]
key_fields = ("Model","Gain","Switch","Level","Solo","SoloLevel")
header_settings = ("model","gain","gain_switch","level","solo","solo_level")
rows_by_key = {tuple(row[k] for k in key_fields): row for row in rows if row["test"] not in ("silence","reference-repeat","solo-repeat")}

def lookup(model, gain, mode, level=50, solo=False, solo_level=50):
    return rows_by_key.get((model,gain,mode,level,solo,solo_level))

def fields(row):
    return (models[row["Model"]],row["Gain"],modes[row["Switch"]],row["Level"],row["Solo"],row["SoloLevel"])

noise={r["Model"]:np.array(r["bands_dbfs"]) for r in rows if r["test"]=="silence"}
bypass = lookup(0,20,0)
bypass_level = np.array(bypass["bands_dbfs"]) if bypass else np.full((2,len(hz)),np.nan)
core_band = (hz>=80) & (hz<=8000)
shape_limit = 0.20

def spectrum(row):
    spectrum_dbfs=np.array(row["bands_dbfs"],dtype=float)
    floor=np.maximum(-105,noise[row["Model"]]+15)
    valid=(spectrum_dbfs>=floor) & (row["peak"]<0.99)
    return np.where(valid,spectrum_dbfs,np.nan)

def thd(row):
    if "harmonics_dbfs" not in row or row["peak"]>=0.99:
        return [None,None]
    h=np.array(row["harmonics_dbfs"])
    return [round(100*np.linalg.norm(10**((c[1:]-c[0])/20)),5) if c[0]>=-90 else None for c in h]

def percentile(values,p):
    return round(float(np.percentile(values,p)),4) if len(values) else None

def profile_delta(row, reference):
    d=spectrum(row)-spectrum(reference)
    use=d[:,core_band]
    samples=use[np.isfinite(use)]
    center=percentile(samples,50)
    return d, center, len(samples), percentile(abs(samples-center),95) if len(samples) else None

def write_csv(name,header,records):
    with (out/name).open("w",newline="",encoding="utf-8") as f:
        writer=csv.writer(f)
        writer.writerow(header)
        writer.writerows(records)

def long_form():
    for row in rows:
        if row["test"]=="silence":
            continue
        data = np.array(row["bands_dbfs"])
        valid=np.isfinite(spectrum(row))
        for i,f in enumerate(hz):
            thru = np.round(data[:,i]-bypass_level[:,i],4) if bypass else (None,None)
            yield (row["test"],*fields(row),round(f,4),*data[:,i],
                   *np.round(data[:,i]-input_dbfs[i],4),
                   *thru,
                   *map(int,valid[:,i]))

write_csv("frequency-response.csv",("test",*header_settings,"frequency_hz","output_left_dbfs","output_right_dbfs",
    "left_vs_sent_stimulus_db","right_vs_sent_stimulus_db","left_vs_thru_db","right_vs_thru_db","valid_left","valid_right"),long_form())

write_csv("capture-summary.csv",("test",*header_settings,"peak_full_scale","thd_h2_to_h10_left_percent","thd_h2_to_h10_right_percent","valid_frequency_channel_count"),
    ((r["test"],*fields(r),round(r["peak"],6),*thd(r),np.count_nonzero(np.isfinite(spectrum(r)))) for r in rows))

comparisons=[]
for row in rows:
    m,g,s,l,solo,sl=(row[k] for k in key_fields)
    base=lookup(m,g,s)
    kind=row["test"]
    if kind=="grid":
        refs=[]
        if g!=20:
            refs.append(("gain_vs_20",lookup(m,20,s)))
        if s!=0:
            refs.append(("switch_vs_low",lookup(m,g,0)))
    elif kind in ("reference-repeat","solo-repeat"):
        refs=[(kind,lookup(m,g,s,l,solo,sl))]
    elif kind in ("solo","level","solo-level"):
        refs=[(kind,base)]
        if kind=="solo-level":
            refs.append(("solo-level_vs_on_50",lookup(m,g,s,solo=True)))
    else:
        refs=[]
    for label,ref in refs:
        if not ref:
            continue
        delta,center,n,p95=profile_delta(row,ref)
        comparisons.append((label,row,ref,center,n,p95))

write_csv("comparisons.csv",("comparison","test",*header_settings[0:1],*("target_"+c for c in header_settings[1:]),
    *("reference_"+c for c in header_settings[1:]),"overlap_80_to_8000_channel_bins","median_level_change_db",
    "p95_absolute_shape_change_db","target_thd_left_percent","reference_thd_left_percent"),
    ((label,row["test"],*fields(row),*fields(ref)[1:],n,c,p,*[thd(x)[0] for x in (row,ref)])
     for label,row,ref,c,n,p in comparisons))

groups = (("reference-repeat",),("solo-repeat",),("solo",),("level",),("solo-level",),("gain_vs_20",),("switch_vs_low",))
for (label,) in groups:
    data=[(r,ref,c,n,p) for k,r,ref,c,n,p in comparisons if k==label and r["Model"]!=0 and n>=60]
    if not data:
        continue
    max_shape=max(data,key=lambda v:v[-1])
    print(label,len(data),"median dB span",min(v[2] for v in data),max(v[2] for v in data),
          "max shape",fields(max_shape[0]),max_shape[-1], "above .2 dB",sum(v[-1]>shape_limit for v in data))

def format_axes(ax):
    ax.set_xscale("log")
    ax.set_xlim(hz[0],hz[-1])
    ax.set_xticks([30,100,300,1000,3000,10000], ["30","100","300","1k","3k","10k"])
    ax.grid(alpha=.18)
    ax.spines[["top","right"]].set_visible(False)
    ax.axhline(0,lw=.85,color="#777")

existing = [m for m in range(len(models)) if lookup(m,20,0)]
fig, axes = plt.subplots(2,1,figsize=(12,8),sharex=True,sharey=True,layout="constrained")
fig.suptitle("IR-200 amp baseline response",fontsize=22,fontweight="bold")
colors=["#0068a1","#bc4d00","#008270","#883d96","#9b7616","#6f6f6f","#00645a","#b1365e"]
for ax, category, ids in zip(axes,("Guitar amps","Bass amps"),(range(1,9),range(9,12))):
    format_axes(ax)
    ax.set_title(category,loc="left",fontweight="bold")
    ax.set_ylabel("Level vs. THRU (dB)")
    for i in ids:
        if i in existing:
            ax.plot(hz,(spectrum(lookup(i,20,0))-bypass_level)[0],label=models[i],color=colors[(i-1)%8],lw=2)
    if ax.get_legend_handles_labels()[0]:
        ax.legend(ncols=4,loc="lower center",frameon=False)
axes[-1].set_xlabel("Frequency (Hz)")
if bypass:
    fig.savefig(out/"amp-baselines.png",dpi=150)
plt.close(fig)

def panel_plot(filename, heading, lines, ylabel):
    f, axs = plt.subplots(4,3,figsize=(15,11),sharex=True,sharey=True,layout="constrained")
    f.suptitle(heading,fontsize=22,fontweight="bold")
    for m,ax in enumerate(axs.flat):
        format_axes(ax)
        ax.set_title(models[m],fontsize=12,loc="left",fontweight="bold")
        for name,color,style,pair in lines:
            row, ref=pair(m)
            if row and ref:
                d,offset,n,p=profile_delta(row,ref)
                if offset is not None:
                    ax.plot(hz,d[0]-offset,style,color=color,lw=1.7)
    for ax in axs[-1]:
        ax.set_xlabel("Frequency (Hz)")
    f.supylabel(ylabel)
    handles=[plt.Line2D([],[],color=color,ls=style,lw=2,label=name) for name,color,style,pair in lines]
    f.legend(handles=handles,loc="outside lower center",ncols=4,frameon=False)
    f.savefig(out/filename,dpi=140)
    plt.close(f)

if not manifest.get("middle_level_pass"):
    panel_plot("gain-and-switch-shape.png","How the Gain knob and gain switch reshape the spectrum",
        [("Gain 60 vs 20, LOW","#2874ab","-",lambda m:(lookup(m,60,0),lookup(m,20,0))),
         ("Gain 120 vs 20, LOW","#188466","-",lambda m:(lookup(m,120,0),lookup(m,20,0))),
         ("MIDDLE vs LOW, Gain 60","#ad491f","--",lambda m:(lookup(m,60,1),lookup(m,60,0))),
         ("HIGH vs LOW, Gain 60","#843898","--",lambda m:(lookup(m,60,2),lookup(m,60,0)))],
        "Change after matching levels (dB)")

    panel_plot("level-and-solo-shape.png","Do Level and Solo change the frequency balance?",
        [("Level 100 vs 50, Gain 20 LOW","#2874ab","-",lambda m:(lookup(m,20,0,100),lookup(m,20,0))),
         ("Level 100 vs 50, Gain 120 HIGH","#188466","-",lambda m:(lookup(m,120,2,100),lookup(m,120,2))),
         ("Solo on vs off, Gain 20 LOW","#ad491f","--",lambda m:(lookup(m,20,0,solo=True),lookup(m,20,0))),
         ("Solo on vs off, Gain 120 HIGH","#843898","--",lambda m:(lookup(m,120,2,solo=True),lookup(m,120,2)))],
        "Change after matching levels (dB)")

if manifest.get("middle_level_pass"):
    panel_plot("middle-level-and-solo-shape.png","Level and Solo at Gain 60, MIDDLE",
        [("Level 100 vs 50","#2874ab","-",lambda m:(lookup(m,60,1,100),lookup(m,60,1))),
         ("Solo on vs off","#ad491f","--",lambda m:(lookup(m,60,1,solo=True),lookup(m,60,1))),
         ("Solo Level 100 vs 50","#188466","-",lambda m:(lookup(m,60,1,solo=True,solo_level=100),lookup(m,60,1,solo=True)))],
        "Change after matching levels (dB)")
