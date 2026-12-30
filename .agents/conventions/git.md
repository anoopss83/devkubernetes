# Git Conventions

## Branching Model

Trunk-based. `main` is the only long-lived branch. Branches are short-lived and merge back to `main`.

## Branch Naming

Pattern: `<type>/<short-description>`, lowercase, hyphen-separated.

Examples (none in history yet): `feature/design-doc`, `fix/registry-port`

## Commit Messages

Format: imperative sentence in sentence case, with no type prefix.

Example from history: `8429231 Add dev cluster requirements, design, and charting record`

## Merge Strategy

Squash merge. Each merged branch becomes one commit on `main`.

## CI Enforcement

None detected.
