---
name: go-api-documentation
description: Write or revise documentation for bir-200-core, including Go package and API comments, usage examples, and developer documentation that explains how to use the library. Use when documenting an API or updating its documented behavior.
---

# Go API documentation

Read the affected implementation and relevant tests first. Identify what the caller is trying to do and which behavior affects their decisions. Verify each promise against the code. For example, knowing that [a backup patch](../../../backup/file.go) is independent of the file tells the caller to use `SetPatch` before encoding. Knowing that [an interrupted pedal write](../../../pedal/patch.go) can apply only part of an edit tells the caller what to read back before retrying.

## Write for the caller

- Open with a short sentence naming the declaration and stating its purpose. Start package summaries with `Package name`. An article is fine for a type, as in “A File is …”.
- Explain the behavior the signature leaves open where it matters. Check units, numbering, ownership, valid zero or nil values, when changes take effect, and what state can remain after an error. A straightforward accessor may need only one sentence.
- Put conventions shared by several declarations on their package or type. Link to related operations with Go doc links such as `[File.SetPatch]`. Use a worked example when the order of calls matters. Prefer a Go `Example…` function with checked output when a small fixture can demonstrate the workflow.
- When looking for a model, read a comparable comment in the installed Go source under `$(go env GOROOT)/src`. See `bytes/buffer.go` for ownership, `os/file.go` for partial writes, and `archive/zip/example_test.go` for a multi-step workflow.

## Check the result

Follow the [repository's Go documentation style](../../../README.md#go-documentation-style) for headings, indented examples, links, and deprecations. Run `gofmt` on edited Go files and inspect representative comments with `go doc`. Run `go test` for examples you add or change.

From the repository root, run `vale --no-global .` and `golangci-lint run ./...`. Run `vale --no-global sync` if the Go grammar has not been installed. Vale checks comment formatting and `revive` checks declaration openings. Review the meaning of the comments against the implementation and tests.
