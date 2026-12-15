# gophinq Roadmap

## Vision

Provide an expressive, type-safe, and performant Go library inspired by C# LINQ and .NET utilities.

## Project Status

The repository foundation and unreleased core query API are implemented. The
API creates queries from slices and materializes results; additional query
operators and utility APIs remain planned. The v0.1.0 milestone is in progress.

## Development Tracking

Implementation work is tracked with GitHub Issues and release Milestones:

- [GitHub Issues](https://github.com/JacobBananalDev/gophinq/issues)
- [GitHub Milestones](https://github.com/JacobBananalDev/gophinq/milestones)

Issues define detailed requirements and acceptance criteria. Milestones organize
work toward release goals.

## v0.1.0 — Initial Release

The current milestone establishes the library foundation and initial public API.

### Core Library

- Establish the core query architecture.
- Provide the initial collection operation set.
- Preserve compile-time type safety for available operations.
- Define predictable iteration, reuse, and lazy-evaluation behavior.
- Keep operations idiomatic, composable, and non-mutating by default.
- Document public APIs and behavioral tradeoffs.

### Quality and API

- Add focused table-driven tests and boundary coverage.
- Add benchmarks for performance-sensitive operations.
- Establish practical GoDoc documentation and examples.
- Maintain zero external runtime dependencies.
- Preserve public API compatibility once an API is released.

## Potential Future Enhancements

Future library areas may include:

- Sorting and additional aggregation operations.
- Numeric utilities.
- String utilities.
- Advanced collection operations such as grouping and joining.
- Allocation optimization and performance improvements.
- A stable public API with compatibility guarantees.

These areas are potential enhancements rather than committed release
requirements. Detailed scope and scheduling will be recorded in GitHub Issues
associated with release milestones.

## Engineering Goals

- Zero external runtime dependencies.
- Compile-time type safety and idiomatic Go APIs.
- Predictable performance and non-mutating operations by default.
- Native Linux, macOS, and Windows support is intended. Compatibility is
  verified only on platforms and toolchains that are actually tested.
- Semantic versioning and accessible contributor experience.
- Development tooling and infrastructure will be introduced only when justified
  by established project needs.

All roadmap features are proposals until implemented and validated.
