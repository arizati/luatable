# Release notes

## Unreleased

- The minimum supported Go version is now **Go 1.27** (previously 1.26).
  The typed lookup methods `Table.GetAs`, `Table.GetSlice`, `Entry.As` and
  `Entry.AsSlice` use generic methods. Existing package-level functions remain
  available on the new toolchain.
