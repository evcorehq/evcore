# evcore

[![CI](https://github.com/evcorehq/evcore/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/evcore/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`evcore` is a Linux package that runs charging stations: a Charging Station
Management System (CSMS) on top of the EVCore protocol engines. See it
on [the website](https://evcore.co/).

> **Status:** in development, before v1.0.0. Settings can change in any
> release. [CHANGELOG.md](CHANGELOG.md) lists each change.
>
> Feel free to install it and give us early feedback: open an
> [issue](https://github.com/evcorehq/evcore/issues/new).

## What it runs

| Service | Program | What it does |
| --- | --- | --- |
| `evcore-ocpp` | The package [evcore-ocpp](https://github.com/evcorehq/ocpp) | The OCPP engine, for OCPP 1.6 and 2.0.1. It has the WebSocket connections of the stations |
| `evcore-csms` | [csms](backend/cmd/csms) | The CSMS: keeps the tokens, tells the engine which ones may charge, and serves the web site |
| `evcore-postgresql` | The [PostgreSQL](https://www.postgresql.org/) of the distribution | The database of the others |
| `evcore-ocpp-gateway` | The package `evcore-ocpp` | Optional, with [a Valkey of your own](#keep-the-stations-connected): has the connections in place of `evcore-ocpp` |

`evcore.target` starts and stops the services together.

A second package, [evcore-zitadel](https://github.com/evcorehq/evcore-zitadel),
signs the users in. It adds the service `evcore-zitadel`, which runs
[Zitadel](https://zitadel.com/): the users, their passwords and who has which
role. Zitadel has the licence AGPL-3.0, so it is a package of its own. You can
leave it out and use
[another OpenID Connect provider](docs/design.md#a-provider-of-your-own), such as
Keycloak.

The CSMS is new. Its [web site](#first-charge) and its [API](#use-the-api)
manage the stations, the sites and the tokens, and show the charging sessions.
[docs/design.md](docs/design.md) lists the next steps, with tariffs, OCPI and
OCPP 2.1.

## Install

The packages that this page describes have no release yet. Version 0.3.0 is
different, and its data does not move to the next version. So build them, with Go,
Node, curl, [GoReleaser](https://goreleaser.com/) v2.20.7 and
[nfpm](https://nfpm.goreleaser.com/) v2.49.2:

```sh
git clone https://github.com/evcorehq/evcore
git clone https://github.com/evcorehq/evcore-zitadel
(cd evcore && goreleaser release --snapshot --clean --skip=sign \
    && packaging/build-ocpp.sh dist/ocpp)
(cd evcore-zitadel && ./build.sh)
```

The second command builds the package `evcore-ocpp`, the engine that `evcore` needs.
`apt` or `dnf` also installs PostgreSQL 16 or later from your distribution. On
arm64, write `arm64` in place of `amd64`, and `aarch64` in place of `x86_64`:

```sh
# Debian, Ubuntu
sudo apt install ./evcore/dist/evcore_*_linux_amd64.deb \
    ./evcore/dist/ocpp/evcore-ocpp_*_linux_amd64.deb \
    ./evcore-zitadel/dist/evcore-zitadel_*_amd64.deb

# Red Hat, Rocky, Alma. Version 9 needs the first line, and later ones do not.
sudo dnf module enable postgresql:16
sudo dnf install ./evcore/dist/evcore_*_linux_amd64.rpm \
    ./evcore/dist/ocpp/evcore-ocpp_*_linux_amd64.rpm \
    ./evcore-zitadel/dist/evcore-zitadel-*.x86_64.rpm
```

The install creates the database, starts the services, and prints the first
password of the user `admin`. It takes about a minute. The host needs 1 GB of
free memory, and Debian 13, Ubuntu 24.04, Enterprise Linux 9, or a later
version.

EVCore runs a PostgreSQL of its own, with the programs of the distribution. It
has its own data and listens on a socket only. A server that is on the host
already stays as it is. On Debian and Ubuntu, the package of PostgreSQL also
starts a server with its own settings. EVCore does not use it, so you can turn it
off when nothing else does:

```sh
sudo systemctl disable --now postgresql
```

You can use a PostgreSQL 16 or later and an OpenID Connect provider of your own.
Set them in `/etc/evcore/evcore.env`, then run
`sudo evcore-setup`, which stops what you replaced. Your data does not move by
itself.

One host runs one engine. When you already use the package `evcore-ocpp` alone,
with its service `ocpp`, its data does not move to EVCore. Stop it first with
`sudo systemctl disable --now ocpp ocpp-gateway`.

### Keep the stations connected

A restart or an upgrade of the engine makes the stations connect again. To keep
them connected, install a Valkey or Redis server with `appendonly yes` and
`maxmemory-policy noeviction`, and set its address in `OCPP_QUEUE_URL`. Then run
`sudo evcore-setup`. It starts the service `evcore-ocpp-gateway`, which has the
connections. It restarts when you upgrade the package `evcore` or `evcore-ocpp`,
and when you run `sudo evcore-setup`.

## Sign in

Open `http://localhost:8081` on the host, or from another computer through
`ssh -L 8081:localhost:8081 <host>`. Sign in as `admin` with the password that
the install printed. Zitadel then asks for a new one.

To open the web site to other computers, set a certificate, the listen address
and `EVCORE_PUBLIC_URL` in the settings, or put a proxy with TLS in front. Then
run `sudo evcore-setup`, because Zitadel needs the address too.

## Users and roles

The link **Users** opens the pages of Zitadel. To add a user:

1. Choose **New**, and enter the name and a first password.
2. Under **Role Assignments** of the user, choose **New**, the project `EVCore`
   and the role.

These roles exist:

| Role | What the user may do |
| --- | --- |
| `admin` | Everything, also the roles |
| `operator` | Runs the stations, the sites and the tokens |
| `viewer` | Sees everything but the roles, and changes nothing |

For other needs, add a role of your own on the page **Roles** of EVCore, and
choose its permissions. Then add a role with the same name in Zitadel, in the
project `EVCore`. A role for the night shift, for example, can start and stop
charges without a change of the stations.

- A change of what a role allows counts at once. A change of who has it, or a
  user that you deactivate, counts after five minutes at most. With a provider of
  your own, [that depends on its tokens](docs/design.md#sign-in).
- Nobody can put more in a role than they may do themselves.
- A role counts for every site, or only for the ones that you choose. With a role
  for some sites, a user sees and changes only the stations and the sessions
  there. The rest does not exist for them. A user can have several roles, for
  example one to see every site and one to run a single site.
- Tokens, roles and the audit log belong to no site, so they need a role for
  every site. So do adding and deleting a site, and a station without a site.

The role `admin` is for EVCore only. To let another user manage the users, make
them an administrator of the organization in Zitadel, under **Administrator
Roles** of that user. The user `admin` of the install is one already.

## First charge

On the web site, as an `admin` or an `operator`:

1. **Stations**, **Add a station**: enter an ID, for example `CP001`. The site
   shows the password of the station once, in the form of each OCPP version. Set
   the one of its version in the station.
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
| `authority.crl` | The revocation list of the authority. The engine refuses each station certificate when the list is not current, so replace the file in time |
| `gateway.crt`, `gateway.key` | The certificate of the gateway, with the host as its common name (CN) and an organization (O), and its key |
| `authority.key` | Optional. With it, EVCore signs the certificates of the stations. Without it, you do |

**EVCore cannot revoke one certificate yet.** To lock a station out, delete it, or
give it another serial number. Keep a copy of `authority.key` in a safe place:
without it, each station needs a new authority.

## Use the API

The CSMS has a JSON API for stations, sites, tokens, charging sessions, OCPP
commands, roles and the audit log. Its OpenAPI contract is at
`http://localhost:8081/api/v1/openapi.yaml`, and in
[openapi.yaml](backend/internal/api/openapi.yaml).

Each program that calls the API has an account in Zitadel, with a role of its
own. Open **Users** as the user `admin`, then:

1. Under **Service Accounts**, create one, for example `billing`, with the access
   token type **JWT**.
2. Under **Role Assignments**, give it a role in the project `EVCore`, such as
   `viewer`, `operator` or a role of your own.
3. Under **Actions**, choose **Generate Client Secret**, and copy the secret.
4. Copy the ID of the project `EVCore`. It is also `EVCORE_OIDC_API_AUDIENCE` in
   `/etc/evcore/sign-in.env`.

The program asks for an access token, which is valid for five minutes, and
sends it with each call:

```sh
project="<ID of the project>"
scope="openid urn:zitadel:iam:org:project:id:$project:aud"
scope="$scope urn:zitadel:iam:org:projects:roles"
token="$(curl -s -u "billing:<secret>" -d grant_type=client_credentials \
    --data-urlencode "scope=$scope" localhost:8081/oauth/v2/token \
    | jq -r .access_token)"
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
| Change a setting | Edit `/etc/evcore/evcore.env`, then `sudo evcore-setup` |
| Give `admin` a new password | `sudo evcore-setup new-admin-password` |
| Read the log | `journalctl -u 'evcore-*'` |
| Turn on `wss` | [Give the stations certificates](#give-the-stations-certificates) |
| Use your own CSMS | Point `OCPP_DECIDER_ADDRESS` at it, then `sudo systemctl disable --now evcore-csms` |
| Back up the database | `sudo runuser -u evcore-postgres -- /usr/lib/evcore/postgresql pg_dump -h /run/evcore-postgresql evcore > evcore.sql`. Do the same with the database `evcore-zitadel`, and keep a copy of `/var/opt/evcore/zitadel`: without its key, nobody can read the secrets of Zitadel |
| Upgrade | Install the new package. It keeps the settings and the data, and restarts the services, so the stations connect again |
| Use a new version of PostgreSQL or `evcore-ocpp` | `sudo apt upgrade` restarts them for EVCore. After `sudo dnf upgrade`, run `sudo systemctl restart evcore.target` |
| Move to a later PostgreSQL | [Upgrade PostgreSQL](#upgrade-postgresql) |
| Remove | `sudo dpkg -r evcore` or `sudo rpm -e evcore`. The settings stay; `sudo dpkg --purge evcore` deletes them. The package `evcore-ocpp` stays too, and starts nothing. The database always stays, in `/var/opt/evcore` |

Only the ports of the stations answer other hosts. The engine API (`8080`), the
web site (`8081`) and the Decider of the CSMS (`8082`) listen on `127.0.0.1`.
The Decider has no authentication, so keep it there. PostgreSQL listens on a
socket only. Zitadel cannot listen on one address only, so its package closes
the port `8083` to other hosts with a rule of nftables.

## Upgrade PostgreSQL

Each major version of PostgreSQL has its own data format. EVCore keeps using the
version that made its data while that version is installed, also next to a later
one. To move the data, for example from 16 to 17, install the new version and
run as root. Leave out the name of a database that this PostgreSQL does not have,
for example `evcore-zitadel` when you use another provider:

```sh
(
set -e   # stop at the first step that fails
systemctl stop evcore.target 'evcore-*'
systemctl start evcore-postgresql
for name in evcore evcore-zitadel; do
  # The copies have secrets, so only root may read them.
  install -m 0600 /dev/null "$name.sql"
  runuser -u evcore-postgres -- /usr/lib/evcore/postgresql pg_dump \
    -h /run/evcore-postgresql "$name" > "$name.sql"
done
systemctl stop evcore-postgresql
mv /var/opt/evcore/postgresql/16 /var/opt/evcore/postgresql-16
evcore-setup database   # makes empty ones
for name in evcore evcore-zitadel; do
  for sql in "DROP DATABASE \"$name\"" "CREATE DATABASE \"$name\" OWNER \"$name\""; do
    runuser -u evcore-postgres -- /usr/lib/evcore/postgresql psql \
      -h /run/evcore-postgresql postgres -c "$sql"
  done
  runuser -u evcore-postgres -- /usr/lib/evcore/postgresql psql \
    -h /run/evcore-postgresql -v ON_ERROR_STOP=1 "$name" < "$name.sql"
done
systemctl start evcore.target
)
```

Delete the two copies and `/var/opt/evcore/postgresql-16` when everything works.

## Build

You need Go 1.26 or later, Node 26 or later, Docker for the tests, and
[GoReleaser](https://goreleaser.com/) v2.20.7:

```sh
goreleaser release --snapshot --clean --skip=sign   # the packages, in dist/
packaging/build-ocpp.sh dist/ocpp                   # the engine
packaging/test/test-package.sh dist/evcore_*_linux_amd64.deb dist/ocpp/evcore-ocpp_*_linux_amd64.deb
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

The website of the product and the company is in
[.github](https://github.com/evcorehq/.github). It shows pictures of the screens
of `frontend/`. After a change of a screen, clone that repository next to this
one and take them again:

```sh
cd frontend
npx playwright install chromium
npm run screenshots
cp screens/*.png ../../.github/website/static/screens/
```

[AGENTS.md](AGENTS.md) has the rules for people and coding agents who change
this repository.

## License

[MIT](LICENSE), copyright Alexis Sánchez.
