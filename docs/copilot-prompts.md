# GitHub Copilot Prompts

## Start a Task

Read `.github/copilot-instructions.md`, `docs/roadmap.md`, and the specified task. Inspect the current repository and identify existing deliverables. Explain objectives, requirements, and acceptance criteria. Guide me through implementation one step at a time. Do not implement or modify files unless explicitly requested.

## Review Implementation

Review my implementation against the active task. Identify correctness issues, edge cases, performance concerns, and deviations from idiomatic Go. Explain recommended improvements without modifying files.

## Validate a Task

Review all acceptance criteria. Execute applicable validation commands. Report passed, failed, incomplete, and untested requirements. Do not mark the task complete without my approval.

## Complete a Task

Summarize the completed implementation and remaining issues or technical debt. Recommend a conventional commit message and the next task. Do not commit or push changes.

## Start Task 001

Read `.github/copilot-instructions.md`, `docs/roadmap.md`, `docs/copilot-prompts.md`, and `docs/tasks/001-project-foundation.md`.

Inspect the current repository and identify which Task 001 deliverables already exist. Guide me through completing Task 001 one step at a time. I want to write and implement the files myself unless I explicitly ask you to make changes.

Explain each step, its purpose, recommended implementation, and how to validate it. Ensure gophinq supports native Go and optional Docker development across Linux, macOS, and Windows.

Do not implement Docker, CI/CD, or library functionality yet. Do not modify files, commit, or push without my approval. Begin with the first incomplete requirement.
