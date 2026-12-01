---
name: go-api-documentation
description: Write or revise documentation for bir-200-core, including Go package and API comments, usage examples, and developer documentation that explains how to use the library. Use when documenting an API or updating its documented behavior.
---

# Go API documentation

Read the affected implementation and relevant tests first. Identify what the caller is trying to do and which behavior affects their decisions. Verify each promise against the code.

## Write for the caller

- Open with a short sentence naming the declaration and stating its purpose. Start package summaries with `Package name`. An article is fine for a type, as in “A File is …”.
- Explain the behavior the signature leaves open where it matters. Check units, numbering, ownership, valid zero or nil values, when changes take effect, and what state can remain after an error. A straightforward accessor may need only one sentence.
- Put conventions shared by several declarations on their package or type. Link to related operations with Go doc links such as `[File.SetPatch]`. Use a worked example when the order of calls matters. Prefer a Go `Example…` function with checked output when a small fixture can demonstrate the workflow.
- When looking for a model, read a comparable comment in the installed Go source under `$(go env GOROOT)/src`. See `archive/zip/example_test.go` for a multi-step workflow.

## Before and after

The “before” comments are illustrative drafts for real library APIs. Use the “after” comments as models for the kind of detail a caller needs.

### Ownership and memory numbering

**Before**

```go
// Patch returns the patch at memory.
```

**After**

```go
// Patch decodes the patch at memory, where 1 is the first memory in the backup.
// The returned patch is independent of the backup. Call [File.SetPatch] to
// apply edits to the backup before encoding it.
```

The second sentence tells callers whether changing a returned value changes its source. The standard library makes that relationship explicit in `bytes.Buffer.Bytes`. [Core implementation](../../../backup/file.go) · [Standard-library example](https://pkg.go.dev/bytes#Buffer.Bytes)

### State after a failed write

**Before**

```go
// EditLive edits the current patch and returns any error.
```

**After**

```go
// EditLive applies edit to the current patch without saving it to pedal memory.
// Keep expectedMemory selected throughout the edit. If edit returns an error,
// EditLive returns before writing to the pedal. The callback runs with the
// session locked and must not call methods on the same session.
//
// An error or cancellation after writing begins can leave part of the edit
// applied. Before retrying, call [Session.ReadLive] to confirm the selected
// memory and inspect its current values. Use a fresh context if ctx was
// canceled. Retry a gain change from 30 to 31 by setting gain to 31.
```

Describe what can have changed when the call fails and how the caller can recover. The `os.File.Write` comment likewise tells callers how to interpret progress when a write returns an error. [Core implementation](../../../pedal/patch.go) · [Standard-library example](https://pkg.go.dev/os#File.Write)

### Zero-value defaults

**Before**

```go
// Options contains measurement options.
```

**After**

```go
// Options controls how measurement captures and qualifies the signal.
// Its zero value uses one stimulus period for settling, three analysis
// windows, and the default qualification thresholds.
```

State what callers get when they omit configuration. The `bytes.Buffer` type comment describes its zero value as an empty buffer ready to use. [Core implementation](../../../response/measure.go) · [Standard-library example](https://pkg.go.dev/bytes#Buffer)


## Check the result

Follow the [repository's Go documentation style](../../../docs/library-guide.md#go-documentation-style) for headings, indented examples, links, and deprecations. Run `gofmt` on edited Go files and inspect representative comments with `go doc`. Run `go test` for examples you add or change.

From the repository root, run `vale --no-global .` and `golangci-lint run ./...`. Run `vale --no-global sync` if the Go grammar has not been installed. Use Vale's formatting errors and prose warnings to revise the draft. `revive` checks declaration openings. Read the rendered synopsis on its own and verify that the comment gives callers the conditions, results, and recovery steps they need.
