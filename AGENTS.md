# AGENTS.md

This file is for people and coding agents who change `evcore`.

## What this repository is

`evcore` is the package that installs the EVCore engines and a CSMS.
[docs/design.md](docs/design.md) explains the choices and the next steps.

| Path | What it holds |
| --- | --- |
| `backend/` | The Go module: the CSMS, in `cmd/csms` and `internal/`. `docs/design.md` lists its packages |
| `backend/go.mod` | The version of each engine that the tests install, in the `tool` lines |
| `frontend/` | The web site: SvelteKit in TypeScript, built to static files |
| `.goreleaser.yaml` | How the programs and the packages are built |
| `packaging/evcore.env` | The settings, with their default values |
| `packaging/postgresql/` | Who can sign in to the PostgreSQL of EVCore |
| `packaging/build-ocpp.sh` | Builds the package `evcore-ocpp`, which `evcore` depends on |
| `packaging/systemd/` | One service for each program, and `evcore.target` |
| `packaging/scripts/` | `evcore-setup`, `evcore-csms` and the scripts of the package |
| `packaging/test/` | The install test, on a clean host in a container |
| `backend/scripts/test-*` | Create tokens and sign in, for the install test |

What belongs to another repository: every OCPP and OCPI rule. A fix of an
engine goes to that engine, and its new version comes here through
`backend/go.mod`. The package of Zitadel, and its version, are in
[evcore-zitadel](https://github.com/evcorehq/evcore-zitadel). The website of the
product and the company, <https://evcore.co/>, is in
[.github](https://github.com/evcorehq/.github).

## Commands

Run the `go` and `make` commands in `backend/`, the `npm` commands in
`frontend/`, and the others in the root.

| Command | What it does |
| --- | --- |
| `go get -tool github.com/evcorehq/ocpp/cmd/ocpp@<version>` | Test with another version of the engine. Run `go mod tidy` after it |
| `make check` | Lint, test and build the Go code. Needs Docker and golangci-lint |
| `make readmes` | Write the README of each Go package from its comments and examples. Change those, not the README. CI checks it |
| `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate` | Generate `internal/postgres/gen` after a change of the SQL |
| `npm ci` | Install the tools of the web site. Needs the Node version of `frontend/.nvmrc` |
| `npm run dev` | Serve the web site with live reload |
| `npm run lint && npm run check && npm test` | Lint, check the types, and load the page in a browser |
| `npm run screenshots` | In `frontend/`: take the pictures of the website into `screens/`, after a change of a screen |
| `goreleaser release --snapshot --clean --skip=sign` | Build the packages in `dist/`. Needs Node |
| `packaging/build-ocpp.sh dist/ocpp` | Build the packages of the engine in `dist/ocpp/`. Run it after `goreleaser`, which empties `dist/` |
| `packaging/test/test-package.sh <package file> <evcore-ocpp package file> [base image]` | Install, charge, upgrade and remove. Needs Docker and Go |
| `packaging/test/test-package-vm.sh <.rpm file> <evcore-ocpp .rpm file>` | The same on a virtual machine with SELinux. Needs KVM and Go |
| `shellcheck packaging/*.sh packaging/*/*.sh scripts/*.sh backend/scripts/*.sh` | Lint the scripts |
| `bats scripts backend/scripts` | Test the scripts |
| `npx markdownlint-cli@0.45.0 --config .markdownlint.json --ignore frontend/node_modules '**/*.md'` | Lint the Markdown files |

## Rules

- The distribution ships PostgreSQL. Use nothing that PostgreSQL 16 does not have:
  Ubuntu 24.04 has this version.
- The code knows OpenID Connect, and no product. What only one provider needs
  goes in its settings.
- The package `evcore-zitadel` uses `/etc/evcore/sign-in.env`, the socket of
  PostgreSQL, `/usr/lib/evcore/postgresql` and the calls of
  `/usr/lib/evcore/zitadel-setup` in `evcore-setup`. A change of one needs a
  change there too.
- A change of the API starts in `backend/internal/api/openapi.yaml`. A client
  must be able to ignore what is new: never remove or rename a field in
  `/api/v1` after the first release. There are two exceptions: v0.3.0
  changed the OCPP commands, and v0.4.0 removes `/users`, because the users are
  at the provider. They are no precedent.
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
