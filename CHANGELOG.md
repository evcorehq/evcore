# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### ⚠ BREAKING CHANGES

- The package depends on the package
  [evcore-ocpp](https://github.com/evcorehq/ocpp) and no longer holds a copy of the
  engine. Before, the two could not be on one host.
- The engine is one service, `evcore-ocpp`, without a queue server. The services
  `evcore-queue` and `evcore-ocpp-gateway-tls` are gone. A restart makes the
  stations connect again. With a Valkey or Redis of your own, the service
  `evcore-ocpp-gateway` keeps them connected while the engine restarts. In the
  settings of an earlier version, set `OCPP_QUEUE_URL="memory://"`, and run
  `sudo evcore-setup`.
- An authority of an earlier version has no revocation list, and the engine needs
  one. Make it with the key of the authority, so the stations keep their
  certificates. `HOST` is the name that the stations use:

  ```sh
  sudo bash -c 'cd /etc/evcore/certificates && openssl ca -gencrl \
      -config <(printf "%s\n" "[ca]" "default_ca=own" "[own]" \
          "database=/dev/null" "default_md=sha256" "crl_extensions=ext" \
          "[ext]" "authorityKeyIdentifier=keyid") \
      -crldays 3650 -cert authority.crt -keyfile authority.key \
      -out authority.crl && chmod 0644 authority.crl'
  sudo rm /etc/evcore/station-tls.env
  sudo evcore-setup station-certificates HOST
  ```

- With an authority of your own, the file `authority.crl` is required in
  `/etc/evcore/certificates`: the engine refuses a certificate without a current
  revocation list (OCPP 2.0.1 and 2.1, A00.FR.705).
- A station of OCPP 2.0.1 or 2.1 on security profile 0 may not connect: the spec
  does not consider it a valid implementation.
- The package depends on the PostgreSQL of the distribution, and no longer holds
  its own. Install it with `apt install ./evcore.deb` or `dnf install
  ./evcore.rpm`: `dpkg -i` and `rpm -i` do not install what it needs.
- The database of an earlier version is PostgreSQL 19. This version does not
  move its data.
- Keycloak and Java are no longer in the package. Install the package
  [evcore-zitadel](https://github.com/evcorehq/evcore-zitadel) with it, or set an
  OpenID Connect provider of your own. Without one, nobody can sign in, and
  charging works. The users of an earlier version do not move. Before you use
  Zitadel on such a host, delete the line `EVCORE_OIDC_CLIENT_SECRET` from
  `/etc/evcore/evcore.env`.
- The page **Users** is a link to the pages of the provider. The calls of the API
  under `/users` and the permission `users.write` are gone. `users.read` shows
  the roles and the link.
- The settings `KC_DB_URL`, `KC_DB_USERNAME` and `KC_DB_PASSWORD` are gone.
- The engine is the development version of ocpp after v0.11.1. Since v0.8.0, its
  API refuses more wrong requests: a ClearChargingProfile that breaks its use
  case, for a station of OCPP 2.0.1 or 2.1
  (Part 2, K10.FR.02 and K10.FR.06), an empty list, and a SetSecurityProfile
  without `securityProfile`. See the
  [changelog of ocpp](https://github.com/evcorehq/ocpp/blob/main/CHANGELOG.md).

### Features

- A new station, and a new password, show the password in the form of each OCPP
  version: `authorizationKey` for OCPP 1.6, and the new field `basicAuthPassword`
  for OCPP 2.0.1 and 2.1 (A00.FR.205). Before, only the first was there, and a
  station of OCPP 2.0.1 or 2.1 does not connect with it.
- The package `evcore` recommends `evcore-zitadel`, which signs the users in with
  Zitadel, and does not need it. The download is 33 MB, not 264 MB.
- `EVCORE_OIDC_USERS_URL` is the page of your provider for the link **Users**, and
  `EVCORE_OIDC_PROXY_PATHS` the pages of it that EVCore forwards.
- PostgreSQL 16 or later works, not only 19.
- `apt`, `dnf` and Homebrew install and update EVCore, from
  [evcorehq/packages](https://github.com/evcorehq/packages) and
  [evcorehq/homebrew-tap](https://github.com/evcorehq/homebrew-tap).
- EVCore has a website: <https://evcore.co/>. Its source is in
  [.github](https://github.com/evcorehq/.github).
- Zitadel can sign the users in, and other providers that do not have the roles in
  the claim `roles`. `EVCORE_OIDC_ROLES_CLAIM` names the claim, and
  `EVCORE_OIDC_SCOPES` what the sign-in asks for.

### Bug Fixes

- `PUT /stations/{id}/security` without `securityProfile` answers 400. It set
  profile 0, which lets the station connect without a password.
- `evcore-setup` can run many times in a row. Before, systemd refused to start
  PostgreSQL after the fifth start in ten seconds.
- On Enterprise Linux, a run of `evcore-setup` while PostgreSQL works no longer
  stops now and then. PostgreSQL removed a file while the setup gave it an SELinux
  label, and after an install Zitadel then did not start.
- A new role, or a user that an admin disabled, reaches an open page after five
  minutes, also when the tokens of the provider are good for longer. The provider
  has to give a refresh token and a new ID token with it, as Zitadel and Keycloak
  do. Some give the first only for the scope `offline_access`.
- The API refuses an ID token that has the audience of the API too.

### Build System

- A package that comes from `main` has the time of its commit in its version, such
  as `0.4.0~next.1798818000`. So `apt` and `dnf` install the later one.
- The distribution ships the security fixes of PostgreSQL and Valkey, so they
  need no release of this package.
- The integration tests run on PostgreSQL 16, the oldest version that EVCore
  supports. `testkit` v0.2.0 starts it.
- By default, `make test-fuzz` runs each target for a number of inputs, not for
  a time. With a time, Go can fail when no input failed.
- The package tests use the conformance kit for ocpp v0.8.0. The older one sent
  no `securityProfile` for profile 0, which the engine refuses now.
- A pull request waits for the package tests only when it changes the packages, a
  command or a migration. `main` still runs them for each commit.

## [v0.3.0] - 2026-12-29

This release brings the engine ocpp v0.6.1. Settings do not change. The upgrade
adds an index to the database of the engine, and sessions go on where they were.

### ⚠ BREAKING CHANGES

- `POST /api/v1/stations/{id}/commands/{action}` takes a command in the words of
  OCPP 2.1, for a station of every version. The engine translates it to the
  version of the station. For a station of OCPP 1.6, change these commands:

  | Before | Now |
  | --- | --- |
  | `RemoteStartTransaction` `{"connectorId": 2, "idTag": "CARD-1"}` | `RequestStartTransaction` `{"evseId": 2, "remoteStartId": 1, "idToken": {"idToken": "CARD-1", "type": "Central"}}` |
  | `RemoteStopTransaction` `{"transactionId": 42}` | `RequestStopTransaction` `{"transactionId": "42"}` |
  | `UnlockConnector` `{"connectorId": 2}` | `UnlockConnector` `{"evseId": 2, "connectorId": 1}` |
  | `ExtendedTriggerMessage` `{"requestedMessage": "SignChargePointCertificate"}` | `TriggerMessage` `{"requestedMessage": "SignChargingStationCertificate"}` |

  Other commands of OCPP 1.6 can have new fields too, such as
  `ChangeAvailability`. `ChangeConfiguration`, `GetConfiguration` and
  `GetDiagnostics` keep their form. An old name gives 404, and an old field
  gives 400. A user without the permission `stations.command` gets 403 for an
  old name, because `charging.control` covers only the new names.
- The answer of a command has the words of OCPP 2.1 too. Its new member
  `exchange` has the two messages as they went over the wire.
- A command for a station that does not exist gives 503, like one for a station
  that is not connected. Before, it gave 404. A user with a role for some sites
  only still gets 404.
- The API of the engine itself, on port 8080, has one set of paths for every OCPP
  version. A program that calls it directly must change: see the
  [changelog of ocpp](https://github.com/evcorehq/ocpp/blob/v0.6.1/CHANGELOG.md).

### Bug Fixes

- `/openapi.json` of the engine names `http://localhost:8080` as the default
  server, and no longer `https://localhost:8080`. A generated client works with a
  new installation without a change.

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

[Unreleased]: https://github.com/evcorehq/evcore/compare/v0.3.0...HEAD
[v0.3.0]: https://github.com/evcorehq/evcore/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/evcorehq/evcore/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/evcorehq/evcore/releases/tag/v0.1.0
