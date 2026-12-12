# GitHub Copilot Instructions

## Project Overview

gophinq is an open-source, type-safe Go library inspired by C# LINQ and .NET utility APIs. It provides expressive, composable collection operations and data transformations while maintaining idiomatic Go practices.

## Development Workflow

- The developer writes implementation code by default.
- Guide the developer one step at a time and explain design choices.
- Do not create, modify, or delete files unless explicitly requested.
- Review and validate developer-written code; identify defects, edge cases, and improvements.
- Never commit, push, merge, or publish without approval.

## Engineering Principles

- Prefer idiomatic Go over direct translations of C#.
- Prefer compile-time type safety and generics where appropriate.
- Avoid unnecessary reflection, abstractions, and allocations.
- Maintain zero external runtime dependencies.
- Prefer non-mutating operations and lazy evaluation where appropriate.
- Document public APIs and their behavior.
- Verify language features against the selected minimum Go version before designing APIs.

## Cross-Platform Support

- Support Linux, macOS, and native Windows.
- Support native Go and optional Docker Compose development.
- Do not require Docker, a particular editor, or a particular shell for native development.
- Avoid platform-specific runtime dependencies.

## Testing and Validation

- Use standard Go testing and prefer table-driven tests.
- Test empty collections, nil values, and boundary conditions.
- Include benchmarks for performance-sensitive operations.
- Validate applicable commands: `go build ./...`, `go test ./...`, `go vet ./...`, `go test -race ./...`, and `go test -bench=. ./...`.
- Use Docker Compose equivalents when requested; run race tests only on supported configurations.
- Do not claim checks pass unless executed; distinguish untested platforms.

## Task Management

- Read the active task in `docs/tasks/` and its acceptance criteria.
- Do not expand scope without approval.
- Report incomplete requirements and validation failures.
- Recommend a commit message when the task is complete.

## Documentation

- Keep documentation concise and accurate.
- Include practical examples for exported APIs.
- Update documentation when public behavior changes.
- Distinguish implemented and planned functionality.
- Do not invent benchmark results or supported features.
