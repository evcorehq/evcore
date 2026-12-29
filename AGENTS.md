# AGENTS.md

This file is for people and coding agents who change `evcore`.

## What this repository is

`evcore` is the package that installs the EVCore engines and a CSMS.
[docs/design.md](docs/design.md) explains the choices and the next steps.

| Path | What it holds |
| --- | --- |
| `backend/` | The Go module: the CSMS, in `cmd/csms` and `internal/`. `docs/design.md` lists its packages |
| `backend/go.mod` | The version of each engine program in the package, in the `tool` lines |
| `frontend/` | The web site: SvelteKit in TypeScript, built to static files |
| `.goreleaser.yaml` | How the programs and the packages are built |
| `packaging/evcore.env` | The settings, with their default values |
| `packaging/postgresql/` | The build of PostgreSQL, with its version |
| `packaging/valkey/` | The build of Valkey, the queue of the engine, with its version |
| `packaging/keycloak/` | The build of Keycloak and Java, with their versions, and the realm |
| `packaging/systemd/` | One service for each program, and `evcore.target` |
| `packaging/scripts/` | `evcore-setup`, `evcore-csms` and the scripts of the package |
| `packaging/test/` | The install test, on a clean host in a container |
| `backend/scripts/test-*` | Create tokens and sign in, for the install test |

What belongs to another repository: every OCPP and OCPI rule. A fix of an
engine goes to that engine, and its new version comes here through
`backend/go.mod`.

## Commands

Run the `go` and `make` commands in `backend/`, the `npm` commands in
`frontend/`, and the others in the root.

| Command | What it does |
| --- | --- |
| `go get -tool github.com/evcorehq/ocpp/cmd/ocpp@<version>` | Ship another version of a program. Run `go mod tidy` after it |
| `make check` | Lint, test and build the Go code. Needs Docker and golangci-lint |
| `make readmes` | Write the README of each Go package from its comments and examples. Change those, not the README. CI checks it |
| `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate` | Generate `internal/postgres/gen` after a change of the SQL |
| `npm ci` | Install the tools of the web site. Needs the Node version of `frontend/.nvmrc` |
| `npm run dev` | Serve the web site with live reload |
| `npm run lint && npm run check && npm test` | Lint, check the types, and load the page in a browser |
| `goreleaser release --snapshot --clean --skip=sign` | Build the packages in `dist/`. Needs Docker, for PostgreSQL and Valkey, and Node |
| `packaging/test/test-package.sh <package file> [base image]` | Install, charge, upgrade and remove. Needs Docker and Go |
| `shellcheck packaging/*/*.sh scripts/*.sh backend/scripts/*.sh` | Lint the scripts |
| `bats scripts backend/scripts` | Test the scripts |
| `npx markdownlint-cli@0.45.0 --config .markdownlint.json --ignore frontend/node_modules '**/*.md'` | Lint the Markdown files |

## Rules

- PostgreSQL gets a new version in `packaging/postgresql/build.sh`. A new major
  version also needs `pg_upgrade`: `docs/design.md` says why.
- Valkey gets a new version in `packaging/valkey/build.sh`.
- Keycloak and Java get a new version in `packaging/keycloak/build.sh`, with
  the checksums.
- `packaging/keycloak/realm.json` makes the realm of a new install only. After
  the first release, a change also needs a step for the installs that exist.
- A change of the API starts in `backend/internal/api/openapi.yaml`. A client
  must be able to ignore what is new: never remove or rename a field in
  `/api/v1` after the first release. The one exception is the version after
  v0.2.0, which changed the OCPP commands. It is not a precedent.
- [docs/testing.md](docs/testing.md) says how to test the Go code.
- A released migration never changes. Add a new one.
- A new setting that an operator needs goes in `packaging/evcore.env`, with
  its reason and a safe default.
- A new service listens on `127.0.0.1` until it has authentication and TLS.
- A new service needs a unit file with `PartOf=evcore.target`, a place in the
  three package scripts and a check in `packaging/test/check-install.sh`.
- The web site needs no Node on the host: each page becomes a static file.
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
