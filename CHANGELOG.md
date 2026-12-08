# Release notes

## v0.4.0 — 2026-12-08

**Requires Go 1.27 or later** (previously Go 1.26).

### Added

- Read typed values from an already parsed table with `Table.GetAs[T]` and
  `Table.GetSlice[T]`, or from individual entries with `Entry.As[T]` and
  `Entry.AsSlice[T]`. Existing package-level functions remain available.

### Fixed

- Long-bracket strings now decode CR, CRLF and LFCR as LF, matching Lua.
  Files with LF-only line endings produce the same strings as before.
- The encoder applies `MaxDepth` to empty containers as well as non-empty ones.
- Lenient parsing rejects empty bracketed keys and reports missing field values
  and mismatched delimiters in constructors it parses. It still skips balanced
  non-literal expressions without validating their contents.
- A positional comparison such as `a == b` is no longer mistaken for an
  assignment. In `{a == b, 42}`, the skipped comparison occupies index 1 and
  `42` stays at index 2.
- `Encoder.EmitSkipped` preserves the newline after a trailing line comment in
  a parsed expression, so the comment cannot hide the next field or closing brace.
