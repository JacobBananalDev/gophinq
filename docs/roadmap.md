# gophinq Roadmap

## Vision

Provide an expressive, type-safe, and performant Go library inspired by C# LINQ and .NET utilities.

## v0.1.0 — Core Collection Library

| Task | Title | Status |
| --- | --- | --- |
| 001 | Project foundation | In progress |
| 002 | Docker development environment | Planned |
| 003 | CI/CD and quality gates | Planned |
| 004 | Core query architecture | Planned |
| 005 | Filtering and transformation | Planned |
| 006 | Collection operations | Planned |
| 007 | Searching and validation | Planned |
| 008 | Lazy evaluation | Planned |
| 009 | Testing and benchmarking | Planned |
| 010 | Documentation and examples | Planned |
| 011 | Initial release | Planned |

## v0.2.0 — Sorting and Aggregation

- OrderBy, OrderByDescending, Reverse
- Sum, Average, Min, Max

## v0.3.0 — Numeric Utilities

- Add, Subtract, Multiply, Divide
- Abs, Clamp, numeric conversions

## v0.4.0 — String Utilities

- Trim, Split, Replace
- IsEmpty, IsBlank, string transformations

## v0.5.0 — Advanced Collections

- GroupBy, Join, SelectMany, Distinct, Chunk, set operations

## v0.6.0 — Performance and Reliability

- Allocation optimization, benchmark comparisons, memory profiling, API consistency

## v1.0.0 — Stable Public API

- Stable API contract, comprehensive documentation, compatibility guarantees

## Engineering Goals

- Zero external runtime dependencies.
- Compile-time type safety and idiomatic Go APIs.
- Predictable performance and non-mutating operations by default.
- Native Linux, macOS, and Windows support, verified in CI.
- Optional Docker development with Docker Compose; no mandatory Docker, Guix, Mise, YSH, or Make.
- Semantic versioning and accessible contributor experience.

All roadmap features are proposals until implemented and validated. The minimum
Go version is 1.27.5; the final query architecture remains undecided.
