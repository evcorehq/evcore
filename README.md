# evcore

[![CI](https://github.com/evcorehq/evcore/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/evcore/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`evcore` is one Linux package that runs charging stations: the EVCore protocol
engines and a Charging Station Management System (CSMS) on top of them.

> **Status:** in development, before v1.0.0. Settings can change in any
> release. [CHANGELOG.md](CHANGELOG.md) lists each change.

## What is in the package

| Service | Program | What it does |
| --- | --- | --- |
| `evcore-ocpp-gateway` | [ocpp-gateway](https://github.com/evcorehq/ocpp-gateway) | Holds the WebSocket connections of the stations |
| `evcore-ocpp` | [ocpp](https://github.com/evcorehq/ocpp) | The OCPP engine, for OCPP 1.6 and 2.0.1 |
| `evcore-csms` | [csms](backend/cmd/csms) | The CSMS: keeps the tokens, tells the engine which ones may charge, and serves the web site |
| `evcore-keycloak` | [Keycloak](https://www.keycloak.org/) 26 | The users, their passwords and their roles |
| `evcore-postgresql` | [PostgreSQL](https://www.postgresql.org/) 19 | The database of the other four |

`evcore.target` starts and stops the five services together.

The CSMS is new. Its [web site](#first-charge) and its [API](#use-the-api)
manage the stations, the sites and the tokens, and show the charging sessions.
[docs/design.md](docs/design.md) lists the next steps, with tariffs, OCPI and
OCPP 2.1.

## Install

One package holds everything, so the host needs no database and no internet
connection. Install the package of a
[release](https://github.com/evcorehq/evcore/releases), for amd64 or arm64:

```sh
sudo dpkg -i evcore_*_linux_amd64.deb   # Debian, Ubuntu
sudo rpm -i evcore_*_linux_amd64.rpm    # Red Hat, Rocky, Alma
```

The install creates the database, starts the services, and prints the first
password of the user `admin`. It takes about a minute. The host needs 1 GB of
free memory, and Debian 13, Ubuntu 24.04, Enterprise Linux 9, or a later
version. A PostgreSQL that is on the host already stays as it is.

You can use a PostgreSQL 19 of your own, for the engine and the CSMS, for
Keycloak, or for both. You can also use another OpenID Connect provider in the
place of Keycloak. Set them in `/etc/evcore/evcore.env`, then run
`sudo evcore-setup`, which stops what you replaced. Your data does not move by
itself.

The package `ocpp` holds the same engine on the same ports. Remove it first.

## Sign in

Open `http://localhost:8081` on the host, or from another computer through
`ssh -L 8081:localhost:8081 <host>`. Sign in as `admin` with the password that
the install printed. Keycloak then asks for a new one.

An admin adds the other users with the link **Manage the users**, and gives each
one a role under **Role mapping**:

| Role | What the user may do |
| --- | --- |
| `admin` | Everything, and manages the users |
| `operator` | Runs the stations and the tokens |
| `viewer` | Sees everything, and changes nothing |

To open the web site to other computers, set a certificate, the listen address
and `EVCORE_PUBLIC_URL` in the settings, or put a proxy with TLS in front.

## First charge

On the web site, as an `admin` or an `operator`:

1. **Stations**, **Add a station**: enter an ID, for example `CP001`. The site
   shows the password of the station once. Set it in the station.
2. **Tokens**, **Add a token**: enter what the card sends, for example `CARD-1`.
3. In the station, set the address `ws://<host>:9000/CP001`.

The station shows as **Online**, and charges with `CARD-1`. Open the station to
start and stop a charge, unlock a connector or send another OCPP command.

## Use the API

The CSMS has a JSON API for stations, sites, tokens, charging sessions, OCPP
commands and the audit log. Its OpenAPI contract is at
`http://localhost:8081/api/v1/openapi.yaml`, and in
[openapi.yaml](backend/internal/api/openapi.yaml).

Each program that calls the API is a client in Keycloak, with a role of its
own. To add one, open **Manage the users** as an admin, then:

1. Under **Clients**, create a client, for example `billing`. Turn on **Client
   authentication** and **Service account roles**, and turn off **Standard
   flow**.
2. Under **Service account roles**, assign the realm role `viewer` or
   `operator`.
3. Copy the secret under **Credentials**.

The program asks for an access token, which is valid for five minutes, and
sends it with each call:

```sh
token="$(curl -s -u "billing:<secret>" -d grant_type=client_credentials \
    localhost:8081/auth/realms/evcore/protocol/openid-connect/token \
    | sed 's/.*"access_token":"\([^"]*\)".*/\1/')"
curl -H "Authorization: Bearer $token" localhost:8081/api/v1/stations
curl -H "Authorization: Bearer $token" -d '{"type":"Soft"}' \
    localhost:8081/api/v1/stations/CP001/commands/Reset
```

## Operate

| To | Do |
| --- | --- |
| Block a token | `sudo evcore-csms token set -blocked CARD-1` |
| List the tokens | `sudo evcore-csms token list` |
| List the last charging sessions | `sudo evcore-csms session list` |
| See who changed what | `GET /api/v1/audit` of the [API](#use-the-api) |
| See every command | `sudo evcore-csms help` |
| Change a setting | Edit `/etc/evcore/evcore.env`, then `sudo systemctl restart evcore.target` |
| Give `admin` a new password | `sudo evcore-setup new-admin-password` |
| Read the log | `journalctl -u 'evcore-*'` |
| Turn on `wss` | Set `OCPP_TLS_CERT_FILE` and `OCPP_TLS_KEY_FILE` |
| Use your own CSMS | Point `OCPP_DECIDER_ADDRESS` at it, then `sudo systemctl disable --now evcore-csms` |
| Back up the database | `sudo runuser -u evcore-postgres -- /opt/evcore/embedded/postgresql/bin/pg_dump -h /run/evcore-postgresql evcore > evcore.sql` |
| Upgrade | Install the new package. It keeps the settings and the data, and restarts the services, so the stations connect again |
| Remove | `sudo dpkg -r evcore` or `sudo rpm -e evcore`. The settings stay; `sudo dpkg --purge evcore` deletes them. The database always stays, in `/var/opt/evcore` |

Only the gateway answers other hosts. The engine API (`8080`), the web site
(`8081`), the Decider of the CSMS (`8082`) and Keycloak (`8083`) listen on
`127.0.0.1`. The Decider has no authentication, so keep it there. PostgreSQL
listens on a socket only.

## Build

You need Go 1.26 or later, Node 26 or later, Docker and
[GoReleaser](https://goreleaser.com/) v2.20.7:

```sh
goreleaser release --snapshot --clean --skip=sign   # the packages, in dist/
packaging/test/test-package.sh dist/*_linux_amd64.deb
make -C backend check   # the linters and the Go tests
```

To work on the web site, start it with live reload:

```sh
cd frontend
npm ci
npm run dev
```

It shows the data of the CSMS on this host. Open it at `http://localhost:5173`,
because the sign-in is for `localhost`. After a change of the API contract, run
`npm run generate` for its TypeScript types.

The first build compiles PostgreSQL, downloads Keycloak and Java, and takes some
minutes.

```sh
packaging/postgresql/check-version.sh   # is there a later PostgreSQL 19?
packaging/keycloak/check-version.sh     # is there a later Keycloak or Java?
```

[AGENTS.md](AGENTS.md) has the rules for people and coding agents who change
this repository.

## License

[MIT](LICENSE), copyright Alexis Sánchez.
