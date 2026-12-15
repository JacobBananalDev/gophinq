# GitHub Copilot Prompts

## Start a GitHub Issue

Read `.github/copilot-instructions.md`, the referenced GitHub issue, and relevant project documentation. If no issue number is provided, infer it from the current branch name and verify that it is the associated issue before proceeding.

Summarize the issue objective, requirements, acceptance criteria, affected areas, and milestone. Check the current branch and worktree state. Recommend the appropriate branch name using:

`<type>/gh-<issue-number>/<short-description>`

Break the implementation into small, independent steps. Before each step, explain its purpose, identify affected files, and recommend an approach. Do not modify files or proceed to another issue without explicit authorization.

## Review an Implementation

Review the developer's changes against the active GitHub issue and project instructions. Identify correctness issues, edge cases, performance concerns, scope deviations, and conflicts with idiomatic Go or public API compatibility.

Explain defects and recommended improvements without modifying files. Do not mark the issue complete or commit changes.

## Validate Changes

Read the active issue's acceptance criteria and identify validation appropriate for the modified files. Use native project commands, including `gofmt -l .` and relevant `go build`, `go test`, `go vet`, race, and benchmark commands.

The shared task runner is available through `./run.ysh`, `./run.sh`, `.\run.ps1` (PowerShell 7.3+), or `go run ./cmd/task`. Use `lint` for vet and gosec and `vuln` for govulncheck when relevant and available. Tool dependencies are prepared explicitly with `go mod download`; do not install or download them automatically during validation. Govulncheck normally accesses the vulnerability database. Run benchmarks separately, and do not use the mutating `fmt` task as a formatting check.

The optional pinned Nix environment can be entered through `./scripts/shell.sh` or `nix develop` from the repository root. Do not install Nix, change its system configuration, or update the lock file without approval.

Repository-managed hooks are optional. Pre-commit validates the staged diff and a temporary index snapshot, not unstaged changes. Do not install or uninstall hooks or change Git configuration without approval.

For documentation-only changes, run applicable documentation checks instead of unnecessary package-level checks. Report passed, failed, incomplete, and untested requirements. Record package-level validation as not applicable when no Go packages exist. Do not modify source files or claim checks passed unless they were executed.

## Complete an Implementation Step

Summarize the implemented behavior and remaining work for the current step. Compare the changes with the active issue requirements and report defects or technical debt.

Review the worktree and recommend only the relevant files to stage. Provide a focused Conventional Commit message and the staging commands. Do not stage, commit, push, merge, close issues, or proceed to another step or issue without confirmation.

## Review Issue Acceptance Criteria

Read the GitHub issue and enumerate each acceptance criterion. Inspect the repository and relevant developer changes to determine whether each criterion is complete, incomplete, or untested.

Do not infer completion from implementation claims or documentation alone. Report evidence, validation gaps, and unresolved requirements without changing files or closing the issue.

## Prepare a Pull Request

Summarize the completed issue implementation, motivation, and approach. List validation performed and note limitations or untested platforms.

Prepare a concise pull request title and description that includes `Closes #<issue-number>` when appropriate. Keep the description tied to the issue and describe no out-of-scope changes.

Do not create or update the pull request, commit, push, merge, or close the issue without approval.

## Investigate and Resolve Bugs

Read the active bug issue and establish the expected behavior, actual behavior, and relevant acceptance criteria. If no issue number is provided, infer it from the branch name and verify that it is the associated issue.

Inspect the smallest applicable code surface and identify a reproducible case. Prefer reproducing the defect with a focused regression test before implementing the fix, where practical.

Explain the likely root cause and recommend a focused implementation. Use native Go tests or a temporary diagnostic approach without modifying source files unless explicitly authorized. After approval, add or update focused tests that cover the defect and relevant boundary cases.
