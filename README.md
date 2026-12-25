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
| `evcore-postgresql` | [PostgreSQL](https://www.postgresql.org/) 19 | The database of the other three |

`evcore.target` starts and stops the four services together.

The CSMS is new. It has no operator login and no list of sessions yet, and its
web site is one page: you manage the tokens with a command. [docs/design.md](docs/design.md)
lists the next steps, with OCPI and OCPP 2.1.

## Install

One package holds everything, so the host needs no database and no internet
connection. Install the package of a
[release](https://github.com/evcorehq/evcore/releases), for amd64 or arm64:

```sh
sudo dpkg -i evcore_*_linux_amd64.deb   # Debian, Ubuntu
sudo rpm -i evcore_*_linux_amd64.rpm    # Red Hat, Rocky, Alma
```

The install creates the database, makes a random API token and starts the
services. It needs Debian 13, Ubuntu 24.04, Enterprise Linux 9, or a later
version. A PostgreSQL that is on the host already stays as it is.

To use a PostgreSQL 19 of your own, set `OCPP_DATABASE_URL` in
`/etc/evcore/evcore.env`. Then run `sudo evcore-setup`, which stops the one of
the package. Your data does not move by itself.

The package `ocpp` holds the same engine on the same ports. Remove it first.

## First charge

Create a station, and a token that may charge:

```sh
token="$(sudo sed -n 's/^OCPP_API_TOKEN="\(.*\)"/\1/p' /etc/evcore/evcore.env)"
curl -X POST localhost:8080/v1/stations \
    -H "Authorization: Bearer $token" -d '{"stationId":"CP001"}'
sudo evcore-csms token set CARD-1
```

The station connects to `ws://<host>:9000/CP001` and charges with `CARD-1`.

## Operate

| To | Do |
| --- | --- |
| Block a token | `sudo evcore-csms token set -blocked CARD-1` |
| List the tokens | `sudo evcore-csms token list` |
| See every token command | `sudo evcore-csms help` |
| Change a setting | Edit `/etc/evcore/evcore.env`, then `sudo systemctl restart evcore.target` |
| Read the log | `journalctl -u 'evcore-*'` |
| Turn on `wss` | Set `OCPP_TLS_CERT_FILE` and `OCPP_TLS_KEY_FILE` |
| Use your own CSMS | Point `OCPP_DECIDER_ADDRESS` at it, then `sudo systemctl disable --now evcore-csms` |
| Back up the database | `sudo runuser -u evcore -- /opt/evcore/embedded/postgresql/bin/pg_dump -h /run/evcore-postgresql evcore > evcore.sql` |
| Upgrade | Install the new package. It keeps the settings and the data, and restarts the services, so the stations connect again |
| Remove | `sudo dpkg -r evcore` or `sudo rpm -e evcore`. The settings stay; `sudo dpkg --purge evcore` deletes them. The database always stays, in `/var/opt/evcore` |

Only the gateway answers other hosts. The engine API (`8080`), the web site
(`8081`) and the Decider of the CSMS (`8082`) listen on `127.0.0.1`. The site
and the Decider have no authentication, so keep them there. PostgreSQL listens
on a socket only.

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

The first build compiles PostgreSQL and takes some minutes.

```sh
packaging/postgresql/check-version.sh   # is there a later PostgreSQL 19?
```

[AGENTS.md](AGENTS.md) has the rules for people and coding agents who change
this repository.

## License

[MIT](LICENSE), copyright Alexis Sánchez.
