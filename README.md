# Gorana

Go implementation of Larana UI technologies.

## Examples

- [Lay out a form row](layout/example_test.go) with a fixed-width label and an input
  that grows to fill the remaining space. Call `Layout` before reading the computed
  positions and sizes with `Export`.
- [Queue two squares](lareq/example_test.go) with the same fill style and use
  `DedupeCtx` to remove the redundant style command without modifying the queue.

Run both examples and check their output from the repository root:

```sh
go test -v -run '^Example' ./layout ./lareq
```

