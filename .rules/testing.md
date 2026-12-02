# Testing Guidelines

## Strategy

- Unit tests for every package, next to the code, in the **same package** (never `_test`
  packages). Cover the happy path and the meaningful failure branches (truncation, overflow,
  unknown message, bad lengths).
- Use `testify/suite`. One suite per type or concern, `s.Run("should ...", ...)` subtests,
  `s.Require()` for fatal preconditions.
- Table tests inside `s.Run` loops for decoders.
- Hand-written `testify/mock` doubles in an `internal/mocks` package next to the owner of the
  interface. No code generation.
- Fixtures: byte fixtures built in Go (helpers that write a frame or a message) rather than
  opaque blobs. Small binary samples cut from real demos may live in `testdata/` (under 64 KB
  each) with a note on how they were produced.

## Real demos

The user's demos are not committed. Tests that need them read the directory from the
`CS16_DEMO_DIR` environment variable and call `s.T().Skip` when it is unset:

```bash
CS16_DEMO_DIR=~/.local/share/Steam/steamapps/common/Half-Life/cstrike make test-demos
```

Real-demo tests use the build tag `demos` so plain `go test ./...` stays fast and hermetic.
They assert invariants that must hold for every demo (the message stream stays in sync to the
end, no unknown message ids, every kill names two known players, rounds do not overlap), not
exact values.

## Fuzzing and benchmarks

- Each decoder entry point has a `FuzzXxx` test with seeds; it must never panic.
- Each hot path has a `BenchmarkXxx`; real-demo benchmarks use the `demos` tag and report
  `b.SetBytes` so `go test -bench` prints MB/s.
