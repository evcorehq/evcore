# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.2.0] - 2026-12-29

This release brings the engine ocpp v0.5.0. Settings and data do not change.

### ⚠ BREAKING CHANGES

- The package has ocpp v0.5.0. The engine now describes its own REST API in
  `/openapi.json` as OpenAPI 3.1, and no longer as OpenAPI 2.0. The operation
  ids, tags and schemas have new names, so generate your client again if you made
  one from this document. The REST API of the engine and the API of `csms` do not
  change.
- The new `/openapi.json` names `https://localhost:8080` as the default server. The
  engine API has no TLS until you set `OCPP_API_TLS_CERT_FILE` and
  `OCPP_API_TLS_KEY_FILE`, so set `http://` in a generated client before that.

### Build System

- CI runs the tests on one Go version, the one that also builds the packages.
- CI runs the short checks in one job.

## [v0.1.0] - 2026-12-28

The first release. Settings can change in any version before v1.0.0.

### Features

- Linux packages, as `.deb` and `.rpm` for amd64 and arm64. One install runs
  the OCPP core, the OCPP gateway and the CSMS, for stations of OCPP 1.6 and
  2.0.1.
- PostgreSQL 19 in the package, so one install needs nothing else on the host.
  A database of your own still works: set `OCPP_DATABASE_URL`.
- Valkey 9 in the package, for the queue between the OCPP core and the gateways.
  A Valkey or Redis server of your own works too: set `OCPP_QUEUE_URL`.
- `csms`: the CSMS. It keeps the tokens in PostgreSQL, and tells the engine
  which ones may charge. `sudo evcore-csms token` adds, blocks, lists and
  removes them.
- Charging sessions from the stations of OCPP 1.6 and 2.0.1, with their energy.
  `sudo evcore-csms session list` prints the last ones.
- A JSON API for stations, sites, tokens, charging sessions and OCPP commands,
  with an OpenAPI contract. Other programs call it with an access token of
  Keycloak. The audit log keeps who changed what.
- A web site on `127.0.0.1:8081`, where users sign in. It shows the stations and
  the charging sessions live. An operator adds stations, sites and tokens, and
  sends OCPP commands. It also shows the audit log.
- Optional certificates for the stations, for the security profiles 2 and 3.
  `sudo evcore-setup station-certificates <host>` makes a certificate authority
  or takes yours, and opens port 9443 with TLS. EVCore signs the certificates
  of the stations and renews them.
- A change of the security profile, the password and the certificate subject of
  a station, on the web site and in the API.
- Users, roles and permissions, on the web site and in the API. An admin adds
  users, gives them roles, and defines new roles from 14 permissions. EVCore
  checks one permission for each call.
- Roles for some sites only. A user then sees and changes the stations and the
  charging sessions of these sites, and nothing else.
- Keycloak 26 in the package, which keeps the users and their passwords. The
  install creates the first admin. Another OpenID Connect
  provider works too: set `EVCORE_OIDC_ISSUER`.

### Build System

- CI and the release build use Go 1.26.12, the latest patch of Go 1.26. Before,
  they used 1.26.0.
- The gateway comes from the module `github.com/evcorehq/ocppgateway`, the new
  name of `github.com/evcorehq/ocpp-gateway`. The program and its services keep
  their names.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

### Documentation

- Every Go package of the backend has a README, made from its comments and
  examples. `make readmes` writes them, and CI checks them.

[Unreleased]: https://github.com/evcorehq/evcore/compare/v0.2.0...HEAD
[v0.2.0]: https://github.com/evcorehq/evcore/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/evcorehq/evcore/releases/tag/v0.1.0
