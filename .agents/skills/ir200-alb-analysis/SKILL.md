---
name: ir200-alb-analysis
description: Inspect, compare, or explain BOSS IR-200 .alb backup files directly in bir-200-core. Use to identify JSON sections, interpret hexadecimal fields, trace patch or IR changes, or reconcile file evidence with the current codec.
---

# Inspect IR-200 ALB backups

Start with [the ALB format map](references/alb-format.md) for section names, patch offsets, and corrections to the early research. For a known field, verify its representation in the linked Go codec. Treat the file as evidence of stored data. A label, an accepted device range, and the audible effect of a setting may each need separate evidence.

## Trace a change

1. Keep the source files intact. Record the device, format revision, and how each export was produced. To isolate a field, use comparable exports from before and after one known change. A repeat export with no edit helps identify unrelated churn.
2. Inventory both files and compare their parsed structure. Object key order and whitespace can change on re-encode. Array order, hexadecimal string spelling, missing keys, and JSON `null` can carry evidence. Report the zero-based record and offset alongside the displayed memory or slot number where applicable.
3. Decode only with the representation supported at that offset. Keep the literal before/after values beside their decoded values. Check the inverse with a second change or an existing fixture. Report uncertainty for unknown bytes and leave them intact. Use the core APIs when editing a backup is part of the task.

From the repository root, run the read-only Python helper:

```console
python .agents/skills/ir200-alb-analysis/scripts/alb_inspect.py inventory before.alb
python .agents/skills/ir200-alb-analysis/scripts/alb_inspect.py diff before.alb after.alb
python .agents/skills/ir200-alb-analysis/scripts/alb_inspect.py diff before.alb after.alb --path /userPatch/5/PATCH%AMP
```

Paths are JSON Pointers. The example selects displayed memory 6. Diff exits with 0 for no differences, 1 for differences, and 2 for input or usage errors. Use `--limit` to bound the printed changes. Large values are summarized with a digest. The helper examines the JSON and leaves field decoding to the core.
