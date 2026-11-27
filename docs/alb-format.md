# IR-200 backup format

The IR Loader writes a JSON object. The observed device and formatRev strings are IR-200 and 0000. The system object contains both SYSTEM and SETUP keys. The userPatch and irData arrays each have 128 positions in a full backup. An empty IR slot is JSON null. A memory number in the public backup API starts at 1. Cabinet positions and IR indexes start at 0.

## Encoding and evidence

Each block offset counts two-digit hexadecimal strings from zero. A single numeric byte uses seven data bits. Wider numeric fields store one hexadecimal nibble per byte, most significant first. In the tables, stored number = value + bias. Frequency, Q, and selector values are indexes. The EQ package supplies the frequency and Q conversions. Ambience time uses tenths of a second. A noise suppressor threshold of zero means off.

The ranges below come from the loader map and USB write/readback on one IR-200. Boundary tests establish the stored representation. The USB audio sweep for the gain curves, filters and time responses is outstanding.

## Memory names, tables and user IRs

| Section and key | Layout and verified behavior |
|---|---|
| userPatch / PATCH%COM | 16 space-padded bytes. The pedal retained seven-bit controls in each position. The existing editor setter accepts printable ASCII. |
| midi / MIDI%PCMAP | 128 destinations, two nibbles each. Program 1 begins at offset 0. Values 0..128 stored. Destination 0 left the selected memory unchanged during the routing test. |
| cabInfo / CABINFO%COM | One favorite flag per cabinet position 0..336. Values 0 and 1 stored. A write of 2 preserved the existing flag. User IR 1 starts at position 209. |
| irInfo / IRINFO%COM | 128 zero-based indexes. All cyclic permutations stored. Swapping indexes 0 and 57 preserved each selected cabinet’s response at six measured frequencies. Further effects are unknown. |
| irData / IRDATA%COM | 32 space-padded name bytes, independent of the original WAV filename. |
| irData / IRDATA%FILE | Four length nibbles followed by 128 pairs of filename nibbles. Length counts UTF-8 bytes. Complete transfers retained lengths 0, 1, 127 and 128. |
| irData / IRDATA%ENCOEF | Opaque encrypted hexadecimal string created by the loader from the coefficient block. Preserve it when editing metadata. An empty slot has no record. |

## Device observations

- Auto Off stores OFF as 0 and 20 minutes as 2. The remaining 10-hour panel choice corresponds to 1. Shutdown timing has not been measured.
- USB mode stores VENDOR as 0 and GENERIC as 1. The panel requires disconnecting USB to change driver mode. Both expose parameter reads. Vendor loopback sent MIX playback to the EFX recording endpoint.
- CAB and EQ link flags leave independent stored channel bytes on the pedal. The existing high-level patch editors mirror linked edits. Cabinet positions 156..208 can be stored even though the selector skips them.
- Internal footswitches, external CTL inputs and EXP have individual Memory/System preferences. An EXP minimum can exceed its maximum. Physical external control travel and analog send/return require separate measurements.

## Parameter layouts

Blocks listed together share byte ordering. A range with equal endpoints denotes a fixed or reserved value.

### `SYSTEM%MODULE`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | AMP | 0..1 | 0 |
| 1 | CABINET | 0..1 | 0 |
| 2 | AMBIENCE | 0..1 | 0 |

### `SYSTEM%PHONES`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | VOLUME | 0..100 | 0 |
| 1 | SURROUND | 0..1 | 0 |
| 2 | AMB_LEVEL | 0..100 | 0 |

### `SYSTEM%EQ` / `SYSTEM%OUT` / `PATCH%EQ`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | LINK | 0..1 | 0 |

### `SYSTEM%EQ_A` / `SYSTEM%EQ_B` / `PATCH%EQ_A` / `PATCH%EQ_B`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | SW | 0..1 | 0 |
| 1 | TYPE | 0..1 | 0 |
| 2 | PEQ_LOW_GAIN | -20..20 | 20 |
| 3 | PEQ_HIGH_GAIN | -20..20 | 20 |
| 4 | PEQ_LEVEL | -20..20 | 20 |
| 5 | PEQ_LOMID_FREQ | 0..29 | 0 |
| 6 | PEQ_LOMID_Q | 0..5 | 0 |
| 7 | PEQ_LOMID_GAIN | -20..20 | 20 |
| 8 | PEQ_HIMID_FREQ | 0..29 | 0 |
| 9 | PEQ_HIMID_Q | 0..5 | 0 |
| 10 | PEQ_HIMID_GAIN | -20..20 | 20 |
| 11 | GEQ_LEVEL | -20..20 | 20 |
| 12 | GEQ_31Hz_GAIN | -20..20 | 20 |
| 13 | GEQ_63Hz_GAIN | -20..20 | 20 |
| 14 | GEQ_125Hz_GAIN | -20..20 | 20 |
| 15 | GEQ_250Hz_GAIN | -20..20 | 20 |
| 16 | GEQ_500Hz_GAIN | -20..20 | 20 |
| 17 | GEQ_1kHz_GAIN | -20..20 | 20 |
| 18 | GEQ_2kHz_GAIN | -20..20 | 20 |
| 19 | GEQ_4kHz_GAIN | -20..20 | 20 |
| 20 | GEQ_8kHz_GAIN | -20..20 | 20 |
| 21 | GEQ_16kHz_GAIN | -20..20 | 20 |

### `SYSTEM%OUT_A` / `SYSTEM%OUT_B`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | TYPE | 0..10 | 0 |

### `SYSTEM%MEMEXT`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | MIN | 1..128 | -1 |
| 1 | MAX | 1..128 | -1 |

### `SYSTEM%USB`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | MODE | 1..2 | -1 |
| 1–2 | VENDOR_DRY_OUT_LEVEL | 0..200 | 0 |
| 3–4 | VENDOR_EFX_IN_LEVEL | 0..200 | 0 |
| 5–6 | VENDOR_EFX_OUT_LEVEL | 0..200 | 0 |
| 7–8 | VENDOR_MIX_IN_LEVEL | 0..200 | 0 |
| 9–10 | GENERIC_EFX_OUT_LEVEL | 0..200 | 0 |
| 11–12 | GENERIC_MIX_IN_LEVEL | 0..200 | 0 |
| 13 | VENDOR_LOOPBACK_SW | 0..1 | 0 |
| 14–15 | VENDOR_LOOPBACK_LEVEL | 0..200 | 0 |
| 16 | GENERIC_LOOPBACK_SW | 0..1 | 0 |
| 17–18 | GENERIC_LOOPBACK_LEVEL | 0..200 | 0 |

### `SYSTEM%MIDI`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | MIDI_THRU | 0..3 | 0 |
| 1 | USB_THRU | 0..3 | 0 |
| 2 | RX_CH | 1..17 | -1 |
| 3 | TX_CH | 1..18 | -1 |
| 4 | RX_PC | 0..1 | 0 |
| 5 | TX_PC | 0..1 | 0 |
| 6 | RX_CC | 0..1 | 0 |
| 7 | TX_CC | 0..1 | 0 |
| 8 | CC_MEMORY_DOWN | 0..63 | 0 |
| 9 | CC_MEMORY_UP | 0..63 | 0 |
| 10 | CC_AMP_GAIN | 0..63 | 0 |
| 11 | CC_AMP_LEVEL | 0..63 | 0 |
| 12 | CC_AMP_SOLO_SW | 0..63 | 0 |
| 13 | CC_AMP_SOLO_LEVEL | 0..63 | 0 |
| 14 | CC_CTL1 | 0..63 | 0 |
| 15 | CC_CTL2 | 0..63 | 0 |
| 16 | CC_EXP | 0..63 | 0 |
| 17 | CC_BYPASS | 0..63 | 0 |

### `SYSTEM%PREF`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | AUTO_OFF | 0..2 | 0 |
| 1 | LCD_CONTRAST | 1..16 | -1 |
| 2 | DISP_MODE | 0..1 | 0 |
| 3 | PANEL_LOCK | 0..1 | 0 |
| 4 | DISP_CAB | 0..1 | 0 |
| 5 | PLAY_CURSOR | 0..1 | 0 |
| 6 | EXP_PDL_HOLD | 0..1 | 0 |

### `SYSTEM%INPUT`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | PREF | 0..10 | 0 |
| 1 | SETTING1 | -20..20 | 20 |
| 2 | SETTING2 | -20..20 | 20 |
| 3 | SETTING3 | -20..20 | 20 |
| 4 | SETTING4 | -20..20 | 20 |
| 5 | SETTING5 | -20..20 | 20 |
| 6 | SETTING6 | -20..20 | 20 |
| 7 | SETTING7 | -20..20 | 20 |
| 8 | SETTING8 | -20..20 | 20 |
| 9 | SETTING9 | -20..20 | 20 |
| 10 | SETTING10 | -20..20 | 20 |

### `SYSTEM%CTRL_PREF`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | FSW_DOWN | 0..1 | 0 |
| 1 | FSW_UP | 0..1 | 0 |
| 2 | CTL1 | 0..1 | 0 |
| 3 | CTL2 | 0..1 | 0 |
| 4 | EXP | 0..1 | 0 |

### `SYSTEM%CTRL_FSW_DOWN` / `SYSTEM%CTRL_FSW_UP` / `SYSTEM%CTRL_CTL1` / `SYSTEM%CTRL_CTL2` / `PATCH%CTRL_FSW_DOWN` / `PATCH%CTRL_FSW_UP` / `PATCH%CTRL_CTL1` / `PATCH%CTRL_CTL2`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | FUNC_TYPE | 0..3 | 0 |
| 1–2 | PRM_MEMORY | 0..129 | 0 |
| 3 | PRM_AMP_SOLO | 0..1 | 0 |
| 4 | PRM_EQ | 0..2 | 0 |
| 5 | PRM_SNDRTN | 0..0 | 0 |

### `SYSTEM%CTRL_EXP` / `PATCH%CTRL_EXP`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | FUNC_TYPE | 0..5 | 0 |
| 1 | AMP_GAIN_MIN | 0..120 | 0 |
| 2 | AMP_GAIN_MAX | 0..120 | 0 |
| 3 | AMP_LEVEL_MIN | 0..100 | 0 |
| 4 | AMP_LEVEL_MAX | 0..100 | 0 |
| 5 | AMP_SOLO_MIN | 0..100 | 0 |
| 6 | AMP_SOLO_MAX | 0..100 | 0 |
| 7–8 | SEND_LEVEL_MIN | 0..200 | 0 |
| 9–10 | SEND_LEVEL_MAX | 0..200 | 0 |
| 11–12 | RTN_LEVEL_MIN | 0..200 | 0 |
| 13–14 | RTN_LEVEL_MAX | 0..200 | 0 |

### `SETUP%COM`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0–1 | SELECTED_MEMORY | 1..128 | -1 |

### `PATCH%AMP`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | TYPE | 0..11 | 0 |
| 1 | GAIN | 0..120 | 0 |
| 2 | LEVEL | 0..100 | 0 |
| 3 | BASS | 0..100 | 0 |
| 4 | MIDDLE | 0..100 | 0 |
| 5 | TREBLE | 0..100 | 0 |
| 6 | GAIN_SW | 0..2 | 0 |
| 7 | SOLO_SW | 0..1 | 0 |
| 8 | SOLO_LEVEL | 0..100 | 0 |

### `PATCH%NS`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | THRESHOLD | 0..100 | 0 |
| 1 | RELEASE | 0..100 | 0 |

### `PATCH%SR`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | SW | 0..1 | 0 |
| 1 | MODE | 0..3 | 0 |
| 2–3 | SEND_LEVEL | 0..200 | 0 |
| 4–5 | RETURN_LEVEL | 0..200 | 0 |
| 6 | ADJUST | 0..100 | 0 |
| 7 | POS | 0..1 | 0 |

### `PATCH%CAB`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | LINK | 0..1 | 0 |
| 1 | OUT_MODE | 0..1 | 0 |
| 2 | ADJUST | 0..100 | 0 |

### `PATCH%CAB_A` / `PATCH%CAB_B`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0–3 | CAB_TYPE | 0..336 | 0 |
| 4 | MIC_LEVEL | 0..100 | 0 |
| 5 | DIR_MIX | 0..100 | 0 |

### `PATCH%AMB`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | MODE | 0..1 | 0 |
| 1 | TYPE | 0..3 | 0 |
| 2 | TIME | 1..100 | 0 |
| 3 | TONE | -50..50 | 50 |
| 4 | EFX_LEVEL | 0..100 | 0 |

### `PATCH%INPUT`

| Offset | Parameter | Value range | Bias |
|---:|---|---:|---:|
| 0 | PREF | 1..10 | 0 |
