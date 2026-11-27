# Go conventions

Use the [Go API documentation skill](.agents/skills/go-api-documentation/SKILL.md) when writing or revising Go comments, API examples, or developer documentation for the library. Check the implementation and tests for the behavior callers rely on. Run `golangci-lint run ./...` and `vale --no-global .` from the repository root.

Use the [IR audio testing skill](.agents/skills/ir-audio-testing/SKILL.md) when a change can affect the sound or timing of a converted impulse response. Run `go test ./ir/... -count=1` from the repository root.

Use the [firmware boundary sweep skill](.agents/skills/ir200-firmware-boundary-sweep/SKILL.md) to compare accepted parameter values or measured audio across firmware versions. Use the [front-panel verification skill](.agents/skills/ir200-front-panel-verification/SKILL.md) when a check depends on the owner operating or observing the pedal.

Use the [IR-200 ALB analysis skill](.agents/skills/ir200-alb-analysis/SKILL.md) when inspecting or comparing `.alb` files directly.

Use `bool` for settings whose two states mean off/on or false/true. Translate between `false`/`true` and the device bytes `0`/`1` in the codec. Use named choices for two distinct modes such as Parametric and Graphic. Keep numeric controls such as Noise Suppressor threshold numeric, including when zero means OFF.

Store raw patch bytes as `byte` (the Go alias for `uint8`). For stored integer parameters, choose `uint8` for ranges within 0..255 and `int8` for signed ranges within -128..127. Choose a wider type when the documented range or an intermediate calculation requires it. Use `int` for lengths, indexes, and integer inputs that must be range-checked before narrowing. Validate against the parameter limits before converting to the storage type. The linter checks direct `int`, array-of-`int`, and slice-of-`int` fields in structs named `Block`. Extend the compact block size test when adding a fixed-size patch block.

Name parameter limits, encoded widths, and block counts for their meaning in the IR-200 format. Reuse the constants in validation and boundary tests, including tests one step outside each limit. Keep independent expectations from the format specification or a saved patch so a change to a constant can be detected. Run `golangci-lint run ./...` to check for magic numbers. Review domain-specific uses of 0 and 1 as well.

# Current Status 

- This package is in development and is not used or relied on by any project, with that in mind we can freely change the API to find what fits best
