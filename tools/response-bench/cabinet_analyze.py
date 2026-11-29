import argparse
import bisect
import csv
import json
from pathlib import Path

import numpy as np


def ratio(row):
    return np.array(row["ratio_real"]) + 1j * np.array(row["ratio_imag"])


def format_bin(value):
    return round(float(value), 5) if np.isfinite(value) else ""


def analyze(source, output):
    meta = json.loads((source / "manifest.json").read_text(encoding="utf-8"))
    restoration = json.loads((source / "restore.json").read_text(encoding="utf-8"))
    if not restoration["restored"] or not restoration["storedVerified"]:
        raise ValueError("The capture has no verified restoration receipt")
    frequencies = meta["frequency_hz"]["cab"]
    names = meta["cabinet_names"]

    with (source / "captures.jsonl").open(encoding="utf-8") as stream:
        rows = [row for line in stream if (row := json.loads(line)).get("grid") == "cab"]
    if not any(row["label"] == "bank-complete" for row in rows):
        raise ValueError("The factory cabinet sweep is incomplete")
    silence = [np.array(row["dbfs"]) for row in rows if row["label"] == "noise"]
    floor = np.maximum(-105, np.max(silence, axis=0) + 15)
    samples = [row for row in rows if row["label"] in ("cabinet", "cab-reference")]
    references = [i for i, row in enumerate(samples) if row["label"] == "cab-reference"]
    if not references or references[0] != 0 or references[-1] != len(samples) - 1:
        raise ValueError("The sweep must start and end with a THRU reference")

    curves = {}
    for i, row in enumerate(samples):
        if row["label"] != "cabinet":
            continue
        if row["peak"] >= .98 or (row["window_p95_db"] or 0) > .75:
            raise ValueError(f"Clipped or unstable cabinet measurement for selection {row['CabA']}")
        spot = bisect.bisect(references, i)
        first, last = references[spot - 1:spot + 1]
        weight = (i - first) / (last - first)
        reference = (1 - weight) * ratio(samples[first]) + weight * ratio(samples[last])
        measured = ratio(row) / reference
        usable = (np.array(row["dbfs"]) >= floor).all(axis=0) & np.isfinite(measured) & (abs(measured) > 1e-9)
        curves[row["CabA"]] = np.where(usable, measured, np.nan)
    if set(curves) != set(range(1, len(names))):
        raise ValueError("The sweep did not contain every factory cabinet")

    output.parent.mkdir(parents=True, exist_ok=True)
    with output.open("w", encoding="utf-8", newline="") as stream:
        writer = csv.writer(stream)
        writer.writerow(("cabinet_selection", "cabinet", "frequency_hz", "response_db",
                         "relative_real", "relative_imag", "relative_phase_deg", "usable"))
        for selection, curve in sorted(curves.items()):
            for hz, value in zip(frequencies, curve, strict=True):
                writer.writerow((selection, names[selection], format_bin(hz),
                                 format_bin(20 * np.log10(np.maximum(abs(value), 1e-9))),
                                 format_bin(value.real), format_bin(value.imag),
                                 format_bin(np.angle(value, deg=True)), int(np.isfinite(value))))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    analyze(args.source, args.output)


if __name__ == "__main__":
    main()
