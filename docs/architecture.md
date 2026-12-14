# Architecture

## Status and Scope

gophinq is a Go library inspired by C# LINQ and .NET utility APIs.

The project foundation is complete, but collection queries and utility APIs
remain planned and have not been implemented. GitHub Issues and Milestones
track implementation work; see the [roadmap](roadmap.md) for release goals.

## Architectural Requirements

These requirements describe the project regardless of current implementation:

- Require Go 1.27.5 or later.
- Maintain zero external runtime dependencies.
- Support native Go development on Linux, macOS, and Windows.
- Use native Go commands as the primary development workflow.
- Avoid unnecessary development infrastructure or tooling dependencies.
- Prefer idiomatic Go and compile-time type safety.
- Favor non-mutating operations and predictable performance.
- Document exported APIs, including behavior, edge cases, and important costs.
- Preserve public API compatibility after public releases unless a breaking
  change is explicitly approved and documented.

Native Linux, macOS, and Windows support is an intentional compatibility goal,
not a claim that every platform has been tested.

## Engineering Principles

- Prefer idiomatic Go over direct translations of C# APIs.
- Use generics for compile-time type safety and expressive composition.
- Favor lazy evaluation when it is idiomatic and avoids unnecessary work.
- Avoid unnecessary reflection, abstractions, and allocations.
- Use standard Go testing, table-driven tests, and benchmarks where appropriate.
- Preserve native cross-platform behavior without platform-specific runtime
  dependencies.

## Proposed Query Architecture

Query types, package boundaries, iteration semantics, reuse behavior, evaluation
strategies, error handling, and public API shape remain open design decisions.
They will be evaluated in a dedicated core query architecture GitHub issue.

Go 1.27 permits methods on concrete types to declare their own type parameters.
This may enable fluent, type-safe transformations between element types.
Interface methods cannot declare type parameters or be implemented by generic
methods, so interface designs must account for that limitation.

These language capabilities are described in the
[Go 1.27 release documentation](https://go.dev/doc/go1.27) and the
[Go blog's generic methods overview](https://go.dev/blog/generic-methods).
They provide implementation options, but do not establish a final API.

The upcoming core query architecture issue must evaluate package boundaries,
standard library `iter.Seq` support, lazy evaluation, reuse semantics, error
handling, and public API compatibility.

## Repository Structure

- `go.mod` defines the module path and minimum Go version.
- `README.md` introduces the project and current status.
- `docs/` contains permanent project guidance and planning documentation.
- `.github/copilot-instructions.md` defines the development workflow.
- `assets/` contains project branding.

Library packages have not yet been established.
