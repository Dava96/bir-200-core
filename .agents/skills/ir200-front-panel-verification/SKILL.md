---
name: ir200-front-panel-verification
description: Verify BOSS IR-200 front-panel behavior with the owner operating the pedal. Use for physical footswitches, display labels, menu choices, USB reconnects, or other checks that need a human action correlated with device readback.
---

# Verify the IR-200 front panel

Read the [recorded panel checks](references/panel-checks.md) when reproducing a previous observation. Use this skill when a human action or display observation is part of the evidence. Use the [firmware boundary sweep](../ir200-firmware-boundary-sweep/SKILL.md) for automated parameter sweeps and repeatable audio comparisons.

1. Name one question and the evidence that would answer it. Record the starting memory or setting, the relevant raw bytes if the connection is available, and the panel label if it matters. Decide how to return to that state before asking the owner to change it.
2. Ask for one physical action and wait for confirmation. Give the current control or menu name, what to do, and what the owner should report. Keep the test to one change at a time. Use the observed label or memory number rather than assuming the next value.
3. Read the relevant value or capture the required effect after the action settles. Align the user's observation with the readback by step. Record display, raw storage, and observed audio or control behavior as distinct evidence. Explicitly label inferred results and steps that were not exercised.
4. Ask the owner to restore settings that require the panel. Verify the original selection, edit buffer, and touched settings by readback where available. If a connection is lost, record what was observed and re-establish the correct route before drawing conclusions or resuming writes.

For a USB mode check, agree on the way back to the starting mode while the panel is accessible. The historical unit required the cable to be disconnected before the panel allowed a change. Close the host connection before the unplug step, wait for the owner to confirm the requested mode and reconnect, then check the enumerated endpoints. See [the core's connection and session guidance](../../../pedal/README.md).
