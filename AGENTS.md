# Go conventions

Before writing API docs, read the implementation and relevant tests. Identify what a caller needs to know to use the API correctly, especially what gets changed, when it takes effect, and what state can remain after an error. Put shared conventions on the package or type, and use a worked example when the caller needs several operations in sequence. Follow the [Go documentation style](README.md#go-documentation-style). Run `golangci-lint run ./...` and `vale --no-global .` from the repository root.

Use `bool` for settings whose two states mean off/on or false/true. Translate between `false`/`true` and the device bytes `0`/`1` in the codec. Use named choices for two distinct modes such as Parametric and Graphic. Keep numeric controls such as Noise Suppressor threshold numeric, including when zero means OFF.

Store raw patch bytes as `byte` (the Go alias for `uint8`). For stored integer parameters, choose `uint8` for ranges within 0..255 and `int8` for signed ranges within -128..127. Choose a wider type when the documented range or an intermediate calculation requires it. Use `int` for lengths, indexes, and integer inputs that must be range-checked before narrowing. Validate against the parameter limits before converting to the storage type. The linter checks direct `int`, array-of-`int`, and slice-of-`int` fields in structs named `Block`. Extend the compact block size test when adding a fixed-size patch block.

Name parameter limits, encoded widths, and block counts for their meaning in the IR-200 format. Reuse the constants in validation and boundary tests, including tests one step outside each limit. Keep independent expectations from the format specification or a saved patch so a change to a constant can be detected. Run `golangci-lint run ./...` to check for magic numbers. Review domain-specific uses of 0 and 1 as well.

# Current Status 

- This package is in development and is not used or relied on by any project, with that in mind we can freely change the API to find what fits best
