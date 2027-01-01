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
| `evcore-ocpp-gateway` | [ocppgateway](https://github.com/evcorehq/ocppgateway) | Holds the WebSocket connections of the stations |
| `evcore-ocpp` | [ocpp](https://github.com/evcorehq/ocpp) | The OCPP engine, for OCPP 1.6 and 2.0.1 |
| `evcore-csms` | [csms](backend/cmd/csms) | The CSMS: keeps the tokens, tells the engine which ones may charge, and serves the web site |
| `evcore-keycloak` | [Keycloak](https://www.keycloak.org/) 26 | The users, their passwords and their roles |
| `evcore-ocpp-gateway-tls` | ocpp-gateway | [Optional](#give-the-stations-certificates): the same with TLS, on a port of its own |
| `evcore-postgresql` | The [PostgreSQL](https://www.postgresql.org/) of the distribution | The database of the others |
| `evcore-queue` | The [Valkey](https://valkey.io/) of the distribution | The queue between the engine and the gateways |

`evcore.target` starts and stops the services together.

The CSMS is new. Its [web site](#first-charge) and its [API](#use-the-api)
manage the stations, the sites and the tokens, and show the charging sessions.
[docs/design.md](docs/design.md) lists the next steps, with tariffs, OCPI and
OCPP 2.1.

## Install

The package needs PostgreSQL 16 or later and Valkey, and `apt` or `dnf` installs
them from your distribution. Get the package of a
[release](https://github.com/evcorehq/evcore/releases), for amd64 or arm64:

```sh
sudo apt install ./evcore_*_linux_amd64.deb   # Debian, Ubuntu

# Red Hat, Rocky, Alma. Version 9 needs the first line, and later ones do not.
sudo dnf module enable postgresql:16
sudo dnf install ./evcore_*_linux_amd64.rpm
```

The install creates the database, starts the services, and prints the first
password of the user `admin`. It takes about a minute. The host needs 1 GB of
free memory, and Debian 13, Ubuntu 24.04, Enterprise Linux 9, or a later
version.

EVCore runs a PostgreSQL and a Valkey of its own, with the programs of the
distribution. Each has its own data and listens on a socket only. A server that
is on the host already stays as it is. On Debian and Ubuntu, the packages of
PostgreSQL and Valkey also start a server with their own settings. EVCore does
not use them, so you can turn them off when nothing else does:

```sh
sudo systemctl disable --now postgresql valkey-server
```

You can use a PostgreSQL 16 or later of your own, for the engine and the CSMS, for
Keycloak, or for both. You can also use a Valkey or Redis server of your own,
and another OpenID Connect provider in the place of Keycloak. Set them in
`/etc/evcore/evcore.env`, then run `sudo evcore-setup`, which stops what you
replaced. Your data does not move by itself.

The package `ocpp` holds the same engine on the same ports. Remove it first.

## Sign in

Open `http://localhost:8081` on the host, or from another computer through
`ssh -L 8081:localhost:8081 <host>`. Sign in as `admin` with the password that
the install printed. Keycloak then asks for a new one.

To open the web site to other computers, set a certificate, the listen address
and `EVCORE_PUBLIC_URL` in the settings, or put a proxy with TLS in front.

## Users and roles

Add the other users on the page **Users**. EVCore shows the first password of a
new user once, and the user changes it at the first sign-in. Each user has one
or more roles:

| Role | What the user may do |
| --- | --- |
| `admin` | Everything, also the users and the roles |
| `operator` | Runs the stations, the sites and the tokens |
| `viewer` | Sees everything but the users, and changes nothing |

For other needs, add a role of your own on the page **Roles**, and choose its
permissions. A role for the night shift, for example, can start and stop charges
without a change of the stations.

- A change of a user or a role counts at once.
- Nobody can give more than they may do themselves, or change a user who may do
  more.
- Nobody can change their own account on this page. So one admin always stays.
- A role counts for every site, or only for the ones that you choose. With a role
  for some sites, a user sees and changes only the stations and the sessions
  there. The rest does not exist for them. A user can have several roles, for
  example one to see every site and one to run a single site.
- Tokens, users and the audit log belong to no site, so they need a role for
  every site. So do adding and deleting a site, and a station without a site.

The user `admin` of the install is also an administrator of Keycloak, with a
link to its console. Only the console changes that user, the programs that call
the API, and the policy for the passwords. To give another user this right, give
them the realm role `keycloak-admin` there.

## First charge

On the web site, as an `admin` or an `operator`:

1. **Stations**, **Add a station**: enter an ID, for example `CP001`. The site
   shows the password of the station once. Set it in the station.
2. **Tokens**, **Add a token**: enter what the card sends, for example `CARD-1`.
3. In the station, set the address `ws://<host>:9000/CP001`.

The station shows as **Online**, and charges with `CARD-1`. Open the station to
start and stop a charge, unlock a connector or send another OCPP command.

## Give the stations certificates

This is off until you turn it on. It opens a second port, `9443`, with TLS, for
the stations with security profile 2 or 3. The stations on port `9000` keep
working. Use the name or the address that the stations connect to:

```sh
sudo evcore-setup station-certificates ocpp.example.com
```

It makes a certificate authority on this host. For each station:

1. Put `/etc/evcore/certificates/authority.crt` in the station, so that it
   trusts the gateway.
2. On the web site, open the station and choose **Change the security**. Select
   profile 2, and enter the serial number and the organization that the station
   puts in its request for a certificate.
3. In the station, set the password, profile 2 and the address
   `wss://ocpp.example.com:9443/CP001`.
4. When the station is online, choose **Ask for a certificate**. The page shows
   when the new certificate ends.
5. Choose **Change the security** again and select profile 3. Set profile 3 in
   the station too.

EVCore asks each station for a new certificate 30 days before the old one ends.

To use an authority of your own, put these files in `/etc/evcore/certificates`
before you run the command:

| File | What it is |
| --- | --- |
| `authority.crt` | The certificate of the authority |
| `gateway.crt`, `gateway.key` | The certificate of the gateway, with the host as its common name (CN), and its key |
| `authority.key` | Optional. With it, EVCore signs the certificates of the stations. Without it, you do |

**You cannot revoke one certificate yet.** To lock a station out, delete it, or
give it another serial number. Keep a copy of `authority.key` in a safe place:
without it, each station needs a new authority.

## Use the API

The CSMS has a JSON API for stations, sites, tokens, charging sessions, OCPP
commands, users, roles and the audit log. Its OpenAPI contract is at
`http://localhost:8081/api/v1/openapi.yaml`, and in
[openapi.yaml](backend/internal/api/openapi.yaml).

Each program that calls the API is a client in Keycloak, with a role of its
own. To add one, open **Keycloak** as the user `admin`, then:

1. Under **Clients**, create a client, for example `billing`. Turn on **Client
   authentication** and **Service account roles**, and turn off **Standard
   flow**.
2. Under **Service account roles**, assign a realm role, such as `viewer`,
   `operator` or a role of your own.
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
| Turn on `wss` | [Give the stations certificates](#give-the-stations-certificates) |
| Use your own CSMS | Point `OCPP_DECIDER_ADDRESS` at it, then `sudo systemctl disable --now evcore-csms` |
| Back up the database | `sudo runuser -u evcore-postgres -- /usr/lib/evcore/postgresql pg_dump -h /run/evcore-postgresql evcore > evcore.sql` |
| Upgrade | Install the new package. It keeps the settings and the data, and restarts the services, so the stations connect again |
| Use a security fix of PostgreSQL or Valkey | `sudo apt upgrade` restarts them for EVCore. After `sudo dnf upgrade`, run `sudo systemctl try-restart evcore-postgresql evcore-queue` |
| Move to a later PostgreSQL | [Upgrade PostgreSQL](#upgrade-postgresql) |
| Remove | `sudo dpkg -r evcore` or `sudo rpm -e evcore`. The settings stay; `sudo dpkg --purge evcore` deletes them, and the messages that wait in the queue. The database always stays, in `/var/opt/evcore` |

Only the gateways answer other hosts. The engine API (`8080`), the web site
(`8081`), the Decider of the CSMS (`8082`) and Keycloak (`8083`) listen on
`127.0.0.1`. The Decider has no authentication, so keep it there. PostgreSQL
and Valkey listen on a socket only.

## Upgrade PostgreSQL

Each major version of PostgreSQL has its own data format. EVCore keeps using the
version that made its data while that version is installed, also next to a later
one. To move the data, for example from 16 to 17, install the new version and
run as root:

```sh
(
set -e   # stop at the first step that fails
systemctl stop evcore.target 'evcore-*'
systemctl start evcore-postgresql
# The copy has the password hashes, so only root may read it.
install -m 0600 /dev/null evcore.sql
runuser -u evcore-postgres -- /usr/lib/evcore/postgresql pg_dump \
  -h /run/evcore-postgresql evcore > evcore.sql
systemctl stop evcore-postgresql
mv /var/opt/evcore/postgresql/16 /var/opt/evcore/postgresql-16
evcore-setup database   # makes an empty one
for sql in 'DROP DATABASE evcore' 'CREATE DATABASE evcore OWNER evcore'; do
  runuser -u evcore-postgres -- /usr/lib/evcore/postgresql psql \
    -h /run/evcore-postgresql postgres -c "$sql"
done
runuser -u evcore-postgres -- /usr/lib/evcore/postgresql psql \
  -h /run/evcore-postgresql -v ON_ERROR_STOP=1 evcore < evcore.sql
systemctl start evcore.target
)
```

Delete `evcore.sql` and `/var/opt/evcore/postgresql-16` when everything works.

## Build

You need Go 1.26 or later, Node 26 or later, Docker for the tests, and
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

The first build downloads Keycloak and Java.

```sh
packaging/keycloak/check-version.sh   # is there a later Keycloak or Java?
```

[AGENTS.md](AGENTS.md) has the rules for people and coding agents who change
this repository.

## License

[MIT](LICENSE), copyright Alexis Sánchez.
