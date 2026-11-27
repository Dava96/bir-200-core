# IR-200 ALB format map

This map reconciles the early patch specification, amp and cabinet mappings, and block notes with the later section inventory and current Go codecs. Widths are the known fields in the observed IR-200 format. An unknown key, trailing byte, or different width is evidence to preserve and investigate.

## File sections

| JSON path | Recorded layout |
|---|---|
| `/device`, `/formatRev` | Observed values `IR-200` and `0000`. The revision describes the backup format. |
| `/userPatch` | Array of memory records, typically 128 in a full backup. Displayed memory 1 is index 0. Each record maps a block key to a byte-string array. |
| `/system` | System and setup blocks, including `SETUP%COM` for selected memory (two nibbles encoding displayed memory minus one). `SYSTEM%CTRL_PREF` selects memory or system scope for each control. `SYSTEM%INPUT` has a preference byte and ten input levels biased by +20. |
| `/midi/MIDI%PCMAP` | 256 entries in the byte array. Each pair encodes the destination for programs 1–128. Destination 0 means unmapped. |
| `/cabInfo/CABINFO%COM` | 337 favorite flags, indexed by the zero-based cabinet position. |
| `/irInfo/IRINFO%COM` | 128 zero-based slot indexes. Compare this table separately from the physical slot array. |
| `/irData` | Array indexed by physical slot minus one. An empty slot is `null`. A populated slot holds a display name, source filename record, and encrypted coefficients. |

The core envelope decoder requires `system`, `userPatch`, `device`, and `formatRev`. It preserves unrecognized top-level sections and tracks omitted optional sections. A successful envelope decode leaves individual patch settings encoded. Use `File.Patch` for a patch decode. [Backup codec](../../../../backup/file.go)

## Patch blocks

Offsets are zero based. Each quoted two-digit hex string holds one byte. A field consisting of two nibbles uses two array entries, each in the range `00`–`0F`.

| Block | Width | Field order or interpretation |
|---|---:|---|
| `PATCH%COM` | 16 | ASCII memory name with trailing spaces. |
| `PATCH%AMP` | 9 | Model, gain, level, bass, middle, treble, gain switch, solo switch, solo level. |
| `PATCH%NS` | 2 | Threshold, release. Threshold `00` is Off. |
| `PATCH%SR` | 8 | Enable, routing mode, send hi/lo, return hi/lo, adjust, position. |
| `PATCH%CAB` | 3 | A/B link, output mode, adjust. |
| `PATCH%CAB_A`, `PATCH%CAB_B` | 6 each | Four position nibbles, microphone level, direct mix. |
| `PATCH%AMB` | 5 | Mode, type, time in tenths of a second, tone biased by +50, effect level. |
| `PATCH%EQ` | 1 | A/B link. |
| `PATCH%EQ_A`, `PATCH%EQ_B` | 22 each | Enable at 0, mode at 1, parametric settings at 2–10, graphic level at 11, ten graphic bands at 12–21. Gain and level use +20 bias. Frequency and Q use tables. |
| `PATCH%INPUT` | 1 | Input profile number 1–10. |
| `PATCH%CTRL_FSW_DOWN`, `PATCH%CTRL_FSW_UP`, `PATCH%CTRL_CTL1`, `PATCH%CTRL_CTL2` | 6 each | Function, memory target hi/lo, solo mode, EQ target, reserved send/return parameter. A memory target of 0 steps down, 1 steps up, and 2 recalls memory 1. |
| `PATCH%CTRL_EXP` | 15 | Function at 0, amp gain min/max at 1–2, amp level at 3–4, solo level at 5–6, send min/max nibble pairs at 7–10, return min/max pairs at 11–14. |

Use the [patch decoder](../../../../bank/decode.go) to locate each block's codec. See the [system layouts](../../../../system/parameters.go), [EQ choices](../../../../eq/parameters.go), [frequency table](../../../../eq/frequency.go), [Q table](../../../../eq/qfactor.go), [switch assignments](../../../../assignment/assignment.go), and [expression offsets](../../../../expression/block.go) for details.

### Worked decodes

- `PATCH%SR` offset 2–3 `["0C","08"]` encodes send level `12 × 16 + 8 = 200`. A single-byte value of `"C8"` is a different representation.
- One EQ gain byte changing from `"14"` to `"19"` changes 0 dB to +5 dB. Byte 0 of the channel block is its enable flag. `PATCH%EQ` offset 0 is the channel link flag.
- Cabinet bytes `["00","01","04","0F","64","00"]` encode position `0×4096 + 1×256 + 4×16 + 15 = 335`, or physical user IR 127. The final two values mean microphone level 100 and direct mix 0. User IR 1 starts at position 209. Position 0 is THRU, 1–144 are BOSS cabinet/mic selections, 145–155 are Celestion selections, and 156–208 are labeled reserved by the core. Use the current table for names within each range. [Cabinet codec](../../../../cabinet/channel.go), [selection table](../../../../cabinet/selection.go)

The early notes labeled `PATCH%AMP` as eight bytes even though the examples contained nine. Early descriptions also treated the shared EQ flag as an enable and offered a tentative generic layout for switch assignments. Use the nine-byte amp layout, the channel link interpretation, and the current assignment fields above. The presence of a link flag alone does not establish that the saved A and B values are identical.

## IR records

- `IRDATA%COM` is the 32-byte ASCII display name with space padding.
- `IRDATA%FILE` has four filename-length nibbles followed by 128 byte positions stored as pairs of nibbles. The filename is UTF-8. Read only the stated length. The slot codec accepts up to 128 UTF-8 bytes, while WAV import derives a base filename of up to 127 bytes.
- `IRDATA%ENCOEF` is an encrypted hex string. Use `ir.Slot.Coefficients` to obtain the 3,354 little-endian 32-bit words or `ir.Slot.WireCoefficients` for the 26,832-nibble MIDI representation. For comparisons, record which representation a digest describes.

Keep the name, filename, slot order, favorite flag, and coefficient data separate when interpreting a diff. A renamed slot can leave the filename and coefficient payload untouched. A changed `IRINFO%COM` entry alone does not show that physical slot data moved. [Slot codec](../../../../ir/slot.go), [WAV importer](../../../../ir/import.go), [coefficient envelope](../../../../ir/coefficient_envelope.go), [IR index](../../../../ir/index.go)
