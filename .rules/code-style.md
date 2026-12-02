# Project Standards for Go Code

## Architecture Overview

Three layers, each with one direction of dependency:

1. **Library** (`pkg/goldsrc/...`): a reusable, dependency-free GoldSrc demo decoder. It knows the
   file format and the network protocol, nothing about highlights, players of interest or the
   app. It never imports `internal/...` (enforced by `internal/architecture`).
2. **Core** (`internal/core/...`): framework and cross-cutting concerns with no business
   knowledge (errors, logging, config). Core never imports a module.
3. **Modules** (`internal/modules/<name>`): vertical slices that each follow Clean Architecture
   internally (domain, use cases, ports, adapters). Modules reach each other only through the
   other module's `domain` and `gateway` packages.

Composition roots wire everything by hand: `cmd/cs16hl/main.go` (CLI) now, the Wails app later.

```text
cmd/cs16hl/                    CLI composition root (scan, analyze)
pkg/goldsrc/bitio              Bit and byte reader for network message buffers
pkg/goldsrc/demo               Demo container: header, directory, frames (streaming)
pkg/goldsrc/delta              Delta descriptions and the delta decoder
pkg/goldsrc/svc                Engine (svc_*) message decoder and user message framing
pkg/goldsrc/usermsg            Typed decoders for the cstrike user messages we use
internal/core/                 apperror, logger
internal/modules/match/        Builds a Match (players, rounds, kills, timeline) from a demo
internal/modules/library/      Finds demos on disk, reads metadata, filters junk
internal/modules/highlight/    Rules that score highlights from a Match
internal/architecture/         Architecture test (go test only)
```

Module dependencies form a DAG: `highlight -> match`, `library -> match` (for metadata types
only, if needed). Nothing depends on `highlight`.

## Module layout

```text
internal/modules/<name>/
  domain/            Entities, value objects, sentinel errors. Pure Go, no I/O.
  gateway/           The narrow public port other modules use, plus its view types.
  usecases/          One file per use case, type <Name>UseCase with Execute(ctx, Input).
  module.go          New(deps...) builds the module by hand and exposes its use cases/gateway.
  internal/
    port/            Private ports the use cases depend on (DemoSource, ...).
    adapter/         Implementations of the ports (for match: the goldsrc adapter).
    mocks/           Hand-written testify mocks of the private ports.
    fixtures/        Module fixtures (domain values).
```

Create only the folders a module needs.

### Import rules

- A module imports only `internal/core/*`, `pkg/*`, and the `domain` and `gateway` packages of
  other modules. Never another module's `usecases` or `internal`.
- Use cases depend on ports (interfaces) in `internal/port`, never on adapters. Only the
  adapter package of `match` imports `pkg/goldsrc/...`; `domain` and `usecases` do not.
- A consumer declares the small interface it needs next to itself (consumer-side interfaces).
- No `shared`/`common`/`utils` packages. Generic code goes in `internal/core`.
- `pkg/goldsrc` never imports `internal`.

## Go conventions

- Go 1.27, `gofmt`, `golangci-lint` clean, lines within 100 columns, tabs.
- **Errors**: return errors, never panic on input. Wrap with `fmt.Errorf("op: %w", err)` in the
  library; library sentinels are exported `Err...` values so callers use `errors.Is`. Modules
  map infrastructure errors with `apperror.New(err, kind, msg)` and keep domain sentinels in
  `domain/errors.go`. Not-found is an explicit error, never `nil, nil`.
- **Input structs** for use cases and for any function with two or more adjacent parameters of
  the same type.
- **Interfaces** only where a consumer needs a seam (a port, several implementations, a test
  double). No interface for a type with one implementation and no consumer seam.
- **Comments**: none, except package docs, exported library API docs in `pkg/goldsrc` (it is a
  library), and non-obvious decisions (for example why a protocol field is read a certain way,
  with a reference to the engine function).
- **SOLID in practice**: one reason to change per package; extend message decoding by adding a
  decoder to a table, not by growing a switch in a caller; depend on small interfaces.
- **DDD in practice**: the ubiquitous language is the game's: Match, Round, Kill, Player, Team,
  Highlight, Clip. Domain types never carry protocol details (slot numbers stay, raw bytes and
  delta structures do not).

## Performance rules (the parser must stream large demos)

Demos are up to ~500 MB and ~670k frames. Targets for the full analyze path on one core:
**at least 100 MB/s** and memory independent of demo size (no reading the whole file into one
slice, no retaining frames).

- Stream frames from an `io.Reader`/`io.ReaderAt` with a reused buffer. Callers that keep data
  copy it.
- No allocation per frame on the hot path: reuse `bitio.Reader` (`Reset`), reuse scratch
  buffers, avoid `fmt` and `interface{}` boxing in loops, avoid maps keyed by strings per
  message.
- Decode only what a consumer asked for. Messages nobody subscribed to are skipped as cheaply
  as the protocol allows (some, like packet entities, still need full delta decoding to find
  their length).
- Every hot path has a benchmark (`Benchmark...`) and is profiled with `-cpuprofile` before
  optimising.

## Reliability rules

- Malformed input never panics and never loops forever: bounds-check every length, cap counts
  (entities, fields, strings) to protocol limits, and stop at the first unrecoverable error
  with an error that says which frame and byte offset failed.
- Truncated demos (no directory, cut frame at EOF) are normal: decode everything up to the
  truncation and report it as a warning, not a failure.
- Fuzz the container and message decoders (`FuzzXxx`) with seeds from real frames.
