# Contributing to gophinq

Thank you for helping build an expressive, type-safe Go library. Contributions
to code, documentation, tests, and design discussions are welcome.

> The library is in early development. See the [README](README.md) for
> implemented functionality and follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Prerequisites

- [Go](https://go.dev/dl/) 1.27.5 or later, as specified in `go.mod`.
- [Git](https://git-scm.com/).

Optionally use the pinned Nix environment described in the
[development guide](README.md#development):

```sh
./scripts/shell.sh
./run.ysh
```

Nix is optional; manually installed dependencies and native Go commands remain
supported. On Windows, the Nix environment uses WSL 2.

Native Go development is intended for Linux, macOS, and Windows. This is a
compatibility goal, not a claim that every platform has been tested. GitHub
Copilot is optional.

## Find or Discuss Work

Browse [GitHub Issues](https://github.com/JacobBananalDev/gophinq/issues) and
[GitHub Milestones](https://github.com/JacobBananalDev/gophinq/milestones) for
current work. Issues are the source of truth for implementation requirements
and acceptance criteria. If your idea is not covered by an issue, open one to
discuss its scope and acceptance criteria before starting substantial work.
Associate issues with a milestone when appropriate.

## Make a Change

If you do not have write access, fork the repository on GitHub and clone your
fork. Keep your local `main` branch synchronized with the repository's `main`.
Contributors with write access should update their clone from `origin`.

Start each feature branch from an up-to-date `main` branch, using:

`<type>/gh-<issue-number>/<short-description>`

For example:

```sh
git switch main
git pull --ff-only origin main
git switch -c feature/gh-42/add-filtering
```

For a fork, configure the original repository as `upstream` and pull from
`upstream main` instead of `origin main`.

Keep changes focused and use small, atomic
[Conventional Commits](https://www.conventionalcommits.org/), for example:

```text
feat: add collection filtering
```

Add tests or documentation appropriate to the change.

## Validate

Run validation appropriate to the changed files. Format Go code with `gofmt`.
When Go packages are present and relevant, use applicable native commands:

```sh
gofmt -l .
go build ./...
go test ./...
go vet ./...
go test -race ./...
go test -bench=. -benchmem ./...
```

Race detection can require CGO and a compatible C compiler for the target
platform. Run race detection and benchmarks only when relevant and supported.
The [development guide](README.md#development) also describes the task
runner, security tools, and optional repository-local Git hooks. For documentation-only
changes, check changed Markdown links and run `git diff --check` instead of
unnecessary package commands. Report checks that could not be run and any
platform limitations.

## Submit a Pull Request

- Describe the motivation and approach, and summarize the changes.
- List validation performed and note limitations or untested platforms.
- Reference the corresponding issue using a closing keyword when appropriate,
  for example `Closes #42`.
- Respond constructively to review feedback.

## Security

Please do not disclose suspected vulnerabilities in public issues or pull
requests. See the [security policy](SECURITY.md) for reporting guidance and the
status of the private reporting channel.
