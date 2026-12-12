# Contributing to gophinq

Thank you for helping build an expressive, type-safe Go library. Contributions
to code, documentation, tests, and design discussions are welcome.

> **Project status:** gophinq is in its foundation stage. Library functionality,
> Docker development, and CI are planned but not yet implemented.

## Get Started

1. Install [Go](https://go.dev/dl/) 1.27.5 or later.
2. Clone the repository and open its root directory.
3. Check your Go version:

   ```sh
   go version
   ```

Native development is supported on Linux, macOS, and Windows. Docker is not
required; an optional Docker Compose workflow is planned.

Read the [roadmap](docs/roadmap.md) and
[architecture](docs/architecture.md) before proposing a change. For substantial
changes, discuss the approach before investing in an implementation.

## Make a Change

- Keep changes focused and consistent with the project's scope.
- Prefer idiomatic Go, compile-time type safety, and non-mutating behavior.
- Preserve zero external runtime dependencies and cross-platform support.
- Format Go code with `gofmt` and follow the repository's editor configuration.
- Document exported APIs and include practical examples where appropriate.
- Add focused tests for new or changed behavior, including empty inputs, nil
  values, and boundary cases where applicable. Prefer table-driven tests.
- Add benchmarks for performance-sensitive operations; do not invent results.

## Validate

The repository does not yet contain Go packages, so package build and test
commands are not currently applicable. Once packages exist, run the checks
relevant to your change from the repository root:

```sh
go build ./...
go test ./...
go vet ./...
go test -race ./...
go test -bench=. ./...
```

Run race tests only on supported configurations with the required toolchain.
Report any checks you could not run, including the platform and reason.
For documentation-only changes, run any applicable documentation checks.

## Submit a Pull Request

1. Review your changes and keep commits focused.
2. Use concise [Conventional Commit](https://www.conventionalcommits.org/)
   messages, such as `docs: clarify contribution guidelines`.
3. Describe the motivation, approach, and relevant issue or task.
4. List the checks you ran and identify any limitations or follow-up work.
5. Respond constructively to review feedback.

## Security

Please do not disclose suspected vulnerabilities in public issues or pull
requests. See the [security policy](SECURITY.md) for reporting guidance and the
status of the private reporting channel.