# Agent Instructions

> Universal entry point for AI coding assistants in this repository.

## Project Overview

Developer Kubernetes cluster on kind, bootstrapped by one idempotent CLI (`devkube up` / `devkube down`) on macOS and Linux. Requirements are in `requirements.md` and the design is in `design.md`. Implementation has not started.

## Tech Stack

- Planned: Go CLI, kind, kubectl, kustomize, helm, Traefik, `registry:3`
- Build, test, lint: none yet (no code in the repo)

## Key Directories

| Directory | Purpose |
|-----------|---------|
| `.scratch/dev-cluster/` | Local markdown tracker: wayfinder map, tickets, research, prototype manifests |

## Conventions

- Git workflow: see [.agents/conventions/git.md](.agents/conventions/git.md)
- PR template: see [.github/pull_request_template.md](.github/pull_request_template.md)

## Project Skills

No project-local skills yet.

## Catalog Extensions

No extensions configured yet.

## Rules for AI Agents

- Do not reintroduce Harbor or an in-cluster image registry without revisiting the decisions in `requirements.md`.
- Do not commit files that contain credentials.
- Skills, if added, live in `.agents/skills/<name>/SKILL.md`. Names are lowercase and hyphenated, and `name` matches the directory.
