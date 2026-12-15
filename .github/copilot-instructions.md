# GitHub Copilot Instructions

## Project Overview

gophinq is an open-source, type-safe Go library inspired by C# LINQ and .NET utility APIs. It provides expressive, composable collection operations and data transformations while maintaining idiomatic Go practices.

## Development Tracking

- GitHub Issues are the source of truth for implementation requirements and acceptance criteria.
- GitHub Milestones associate issues with release goals.
- Pull requests must reference their corresponding GitHub issue using closing keywords when appropriate.
- Read the current issue before starting implementation.
- Preserve existing architectural decisions and project standards unrelated to tooling.
- Prioritize core library functionality over development tooling.
- Avoid introducing unnecessary development infrastructure. Introduce tooling only when justified by project needs.
- Do not expand scope beyond the active issue without approval.

## Branch Naming

Use:

`<type>/gh-<issue-number>/<short-description>`

Supported types:

- `feature`
- `bugfix`
- `chore`
- `docs`
- `refactor`
- `perf`
- `test`

## Development Workflow

- The developer writes implementation code by default.
- Explain the objective and rationale before implementation.
- Identify affected files and recommend an implementation.
- Do not create, modify, or delete files unless explicitly authorized.
- Review developer changes and identify correctness, edge-case, performance, idiom, and scope issues.
- Make small, focused, atomic Conventional Commits.
- Stage only files relevant to the current implementation step.
- Wait for the developer to confirm that the current commit is complete before proceeding to the next implementation step.
- Do not automatically advance to another issue.
- Never commit, push, merge, close issues, or create pull requests without approval.
- When implementation is complete, recommend a Conventional Commit message and provide staging commands.

## Engineering Principles

- Prefer idiomatic Go over direct translations of C# APIs.
- Prefer compile-time type safety and generics where appropriate.
- Avoid unnecessary reflection, abstractions, and allocations.
- Maintain zero external runtime dependencies.
- Prefer non-mutating operations and lazy evaluation where appropriate.
- Preserve public API compatibility after public releases unless a breaking change is explicitly approved and documented.
- Document public APIs and their behavior.
- Verify language features against the minimum Go version before designing APIs.
- Preserve native Linux, macOS, and Windows support.

## Testing and Validation

- Use standard Go testing and prefer table-driven tests.
- Test empty collections, nil values, and boundary conditions.
- Add benchmarks for performance-sensitive operations.
- An optional pinned Nix development environment is available through `./scripts/shell.sh` or `nix develop` from the repository root. Do not install Nix, change its system configuration, or update the flake lock without approval.
- The primary task entry point is `./run.ysh`; `./run.sh`, `.\run.ps1` (PowerShell 7.3+), and `go run ./cmd/task` are alternatives. Run an entry point without arguments to list tasks.
- `fmt` modifies files. Use `gofmt -l .` for non-mutating formatting checks; run benchmarks separately.
- `lint` runs vet and gosec; `vuln` runs govulncheck. Tool versions are pinned in `go.mod`; prepare dependencies explicitly with `go mod download`, never automatically during validation.
- Scanner subprocesses disable module and toolchain downloads. The initial `go run` follows the normal Go environment; govulncheck normally accesses the vulnerability database.
- Git hooks are optional and installed with `go run ./cmd/hooks install`. Never install or uninstall hooks or change Git configuration without approval. Pre-commit checks the staged diff and a temporary snapshot of staged files, not unstaged edits.
- Use native Go commands for validation:

  ```sh
  gofmt -l .
  go build ./...
  go test ./...
  go vet ./...
  go test -race ./...
  go test -bench=. -benchmem ./...
  ```

- If no Go packages exist, record package-level validation as not applicable.
- Execute race detection and benchmarks only when applicable and supported by the environment.
- Do not modify source files during validation without approval.
- Do not claim checks pass unless executed.
- Distinguish untested platforms and unavailable tooling.
- Documentation-only changes require applicable documentation checks rather than package validation.

## Documentation

- Keep documentation concise and accurate.
- Include practical examples for exported APIs.
- Use idiomatic GoDoc comments for exported identifiers.
- Update documentation when public behavior changes.
- Distinguish implemented and planned functionality.
- Do not invent benchmark results or supported features.
