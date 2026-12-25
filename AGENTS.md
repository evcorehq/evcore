# AGENTS.md

This file is for people and coding agents who change `evcore`.

## What this repository is

`evcore` is the package that installs the EVCore engines and a CSMS.
[docs/design.md](docs/design.md) explains the choices and the next steps.

| Path | What it holds |
| --- | --- |
| `go.mod` | The version of each program in the package, in the `tool` lines |
| `.goreleaser.yaml` | How the programs and the packages are built |
| `packaging/evcore.env` | The settings, with their default values |
| `packaging/systemd/` | One service for each program, and `evcore.target` |
| `packaging/scripts/` | `evcore-setup` and the scripts of the package |
| `packaging/test/` | The install test, on a clean host in a container |

What belongs to another repository: every OCPP and OCPI rule. A fix of an
engine goes to that engine, and its new version comes here through `go.mod`.

## Commands

| Command | What it does |
| --- | --- |
| `go get -tool github.com/evcorehq/ocpp/cmd/ocpp@<version>` | Ship another version of a program. Run `go mod tidy` after it |
| `goreleaser release --snapshot --clean --skip=sign` | Build the packages in `dist/` |
| `packaging/test/test-package.sh <package file> [base image]` | Install, charge, upgrade and remove. Needs Docker and Go |
| `shellcheck packaging/scripts/*.sh packaging/test/*.sh scripts/*.sh` | Lint the scripts |
| `bats scripts` | Test the release scripts |
| `npx markdownlint-cli@0.45.0 --config .markdownlint.json '**/*.md'` | Lint the Markdown files |

## Rules

- A new setting that an operator needs goes in `packaging/evcore.env`, with
  its reason and a safe default.
- A new service listens on `127.0.0.1` until it has authentication and TLS.
- A new service needs a unit file with `PartOf=evcore.target`, a place in the
  three package scripts and a check in `packaging/test/check-install.sh`.
- Test tools stay out of `go.mod`, so they cannot change the versions of the
  programs in the package.
- A change updates the README, the design and a line under `Unreleased` in
  `CHANGELOG.md`, in the same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/).
- **Commits** follow
  [Conventional Commits](https://www.conventionalcommits.org/).
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1): lead with the point, short sentences,
  active voice.
