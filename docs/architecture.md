# Architecture

## Status and Scope

gophinq is a Go library inspired by C# LINQ and .NET utility APIs. The project
is in its foundation stage: collection queries and other utilities are planned,
not implemented. See the [roadmap](roadmap.md) for proposed milestones.

## Requirements

- Require Go 1.27.5 or later.
- Maintain zero external runtime dependencies.
- Support native Go development on Linux, macOS, and Windows.
- Keep Docker optional; a Docker Compose development workflow is planned, not
  implemented.
- Use Go 1.27.5 as the baseline for future Docker and CI configurations.

## Design Principles

- Prefer idiomatic Go over direct translations of C# APIs.
- Use generics for compile-time type safety and expressive composition.
- Favor non-mutating operations and predictable performance.
- Document exported APIs, including their behavior and any important costs.
- Avoid unnecessary reflection, abstractions, and allocations.

## Future Query Architecture

Go 1.27 permits methods on concrete types to declare their own type parameters.
This may enable fluent, type-safe transformations between element types.
Interface methods cannot declare type parameters or be implemented by generic
methods, so any future interface design must account for that limitation.

The query architecture should evaluate the standard library's `iter.Seq` and
lazy evaluation alongside other idiomatic approaches. Package boundaries,
iteration and reuse semantics, error handling, and the public API remain open
decisions for the core query architecture task.

## Repository Structure

- `go.mod` defines the module path and minimum Go version.
- `README.md` introduces the project and its current status.
- `docs/` contains the roadmap, task descriptions, and project guidance.
- `.github/copilot-instructions.md` describes the project's Copilot workflow.
- `assets/` contains the project mascot.

Library packages and Docker or CI configurations have not yet been established.