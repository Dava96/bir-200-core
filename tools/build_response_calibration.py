import argparse
import csv
import gzip
import json
import math
from collections import defaultdict
from pathlib import Path
from statistics import median

parser = argparse.ArgumentParser()
parser.add_argument("research", type=Path)
parser.add_argument("output", type=Path)
args = parser.parse_args()
root = args.research

def rows(name):
    with (root / name).open(encoding="utf-8", newline="") as handle:
        yield from csv.DictReader(handle)

def value(row, column):
    return float(row[column]) if row[column] else None

def scaled(number):
    return -32768 if number is None else round(100 * number)

modes = ("LOW", "MIDDLE", "HIGH")
tone_dir = root / "tone-controls-by-gain-and-solo"
meta = json.loads((tone_dir / "manifest.json").read_text(encoding="utf-8"))
names = meta["models"]
knobs = ("Bass", "Middle", "Treble")

def key(amp, mode, solo, gain):
    return f"{names.index(amp)}/{modes.index(mode)}/{int(solo == 'True')}/{gain}"

amp_hz = sorted({float(r["frequency_hz"]) for r in rows("frequency-response.csv")})
amp_index = {hz: i for i, hz in enumerate(amp_hz)}
amp = {}
thru = {}
tone_rows = "tone-controls-by-gain-and-solo/tone-response.csv"
for r in rows(tone_rows):
    if r["amp"] == "THRU" and r["control"] == "Bass" and r["value"] == "0":
        thru[float(r["frequency_hz"])] = float(r["midpoint_left_dbfs"])
assert len(thru) == len(amp_hz)
def anchor(k):
    return amp.setdefault(k, {"tone": {}, "correction": {}})

def arr():
    return [-32768] * len(amp_hz)

def set_point(d, field, i, v):
    if field not in d:
        d[field] = arr()
    d[field][i] = scaled(v)

for r in rows(tone_rows):
    if r["amp"] == "THRU":
        continue
    k = key(r["amp"], r["mode"], r["solo"], r["gain"])
    a = anchor(k)
    hz = float(r["frequency_hz"])
    i = amp_index[hz]
    a["level"] = int(r["amp_level"])
    if r["usable_left"] == "1" and r["midpoint_left_dbfs"]:
        set_point(a, "base", i, float(r["midpoint_left_dbfs"]) - thru[hz])
    point = f"{knobs.index(r['control'])}/{r['value']}"
    set_point(a["tone"], point, i, value(r, "delta_left_db") if r["usable_left"] == "1" else None)

for r in rows("tone-preview-validation/measured-and-predicted.csv"):
    if r["test"] != "interpolation" or r["channel"] != "L" or r["amp"] == "THRU":
        continue
    a = anchor(key(r["amp"], r["mode"], r["solo"], r["gain"]))
    updates = [(i, int(r[k.lower()])) for i, k in enumerate(knobs) if int(r[k.lower()]) != 50]
    assert len(updates) == 1
    i, pos = updates[0]
    set_point(a["tone"], f"{i}/{pos}", amp_index[float(r["frequency_hz"])],
              value(r, "measured_delta_db") if r["usable"] == "1" else None)

for r in rows("tone-interaction-corrections/calibration-corrections.csv"):
    a = anchor(key(r["amp"], r["mode"], r["solo"], r["gain"]))
    corner = "/".join(r[k.lower()] for k in knobs)
    set_point(a["correction"], corner, amp_index[float(r["frequency_hz"])], value(r, "correction_left_db"))

def state(r):
    return tuple(r[k] for k in ("model", "gain_switch", "solo", "gain", "level", "solo_level"))

bad = {state(r) for r in rows("capture-summary.csv") if float(r["peak_full_scale"]) >= .98}
for r in rows("frequency-response.csv"):
    if (r["test"] != "grid" or r["gain"] not in ("0", "90") or r["model"] == "THRU"
            or state(r) in bad or r["valid_left"] != "1"):
        continue
    a = anchor(key(r["model"], r["gain_switch"], r["solo"], r["gain"]))
    a["level"] = int(r["level"])
    set_point(a, "base", amp_index[float(r["frequency_hz"])], value(r, "left_vs_sent_stimulus_db"))

volume_offsets = defaultdict(list)
reference_level = "50"
for prefix in ("", "gain-60-middle/"):
    invalid = {state(r) for r in rows(prefix + "capture-summary.csv") if float(r["peak_full_scale"]) >= .98}
    for parameter, control, sweep, reference in (
        ("amp", "level", "level", "grid"),
        ("solo", "solo_level", "solo-level", "solo"),
    ):
        windows = defaultdict(dict)
        for r in rows(prefix + "frequency-response.csv"):
            if r["test"] not in (sweep, reference) or r["model"] == "THRU":
                continue
            if r["valid_left"] != "1" or state(r) in invalid:
                continue
            position = r[control]
            if (r["test"] == reference) != (position == reference_level):
                continue
            hz = float(r["frequency_hz"])
            if 100 <= hz <= 4000:
                reference_state = state({**r, control: reference_level})
                windows[reference_state, hz][position] = float(r["output_left_dbfs"])
        for (reference_state, _), samples in windows.items():
            if reference_level not in samples or len(samples) < 2:
                continue
            name, mode, *_ = reference_state
            profile = f"{names.index(name)}/{modes.index(mode)}/{parameter}"
            for position, db in samples.items():
                volume_offsets[f"{profile}/{position}"].append(db - samples[reference_level])
volume = {key: scaled(median(offsets)) for key, offsets in volume_offsets.items()}

cab_raw = defaultdict(list)
for r in rows("dense-response-retest/dense-factory-cabinet-responses.csv"):
    hz = float(r["frequency_hz"])
    if 20 <= hz <= 20000:
        cab_raw[int(r["cabinet_selection"])].append((hz, value(r, "response_db"), value(r, "relative_phase_deg")))
full = [r[0] for r in cab_raw[1]]
count = len(full)
bucket = [round(500 * math.log(f / 20) / math.log(1000)) for f in full]
selected = sorted({0, count - 1, *(i for i in range(1, count) if bucket[i] != bucket[i - 1])})
cab_hz = [full[i] for i in selected]
cab = {}
for i, trace in cab_raw.items():
    assert full == [r[0] for r in trace]
    packed = []
    for n, j in enumerate(selected):
        lo = selected[n - 1] + 1 if n else j
        db, phase = trace[j][1:]
        if any(trace[k][1] is None for k in range(lo, j + 1)):
            db, phase = None, None
        packed.extend((scaled(db), scaled(phase)))
    cab[i] = packed
assert set(cab) == set(range(1, 156)) and len(amp) >= 198, (len(cab), len(amp))
payload = dict(ampHz=amp_hz, amp=amp, volume=volume, cabHz=cab_hz, cab=cab)
args.output.parent.mkdir(parents=True, exist_ok=True)
args.output.write_bytes(gzip.compress(json.dumps(payload, separators=(",", ":")).encode(), mtime=0))
