# Design of evcore

## Goal

One package installs everything an operator needs to run charging stations.
Each component can be replaced.

`reference-csms` is a separate tool, for people who only want to use and test
the OCPP engine. This package is the full product.

## Rules

- This repository imports no engine package in its own code. A program here
  talks to the engines through their public APIs.
- Each engine is its own product and runs without `evcore`.
- `backend/go.mod` pins the version of each engine program in the package, with a
  `tool` line. To ship a new version, change it there.
- The package holds everything it needs, as GitLab's does. Each component can
  be replaced by one of the operator.

## Who owns what

| Data or job | Owner |
| --- | --- |
| Stations, credentials, protocol state | OCPP engine |
| Parties, OCPI credentials tokens, endpoints | OCPI engine |
| Operators, sites, tokens, tariffs, sessions, charge detail records | CSMS |
| Install, settings, upgrade, service control | This package |

## The package

```mermaid
flowchart LR
  station["Charging station"] --> gateway["evcore-ocpp-gateway"]
  gateway -- "queue in PostgreSQL" --> core["evcore-ocpp"]
  core -- "Decider" --> csms["evcore-csms"]
  csms -- "schema csms" --> database[("PostgreSQL")]
```

- **One settings file.** `/etc/evcore/evcore.env` holds the settings of every
  service. The programs already read environment variables.
- **One database.** The engine and the CSMS share the database `evcore`. The
  CSMS keeps its tables in a schema of its own.
- **One secret.** The install makes a random token for the engine API. Only the
  core gets it, until the CSMS calls that API.
- **One user.** The services run as the system user `evcore`, which signs in
  to PostgreSQL through the local socket without a password. PostgreSQL has
  its own user, `evcore-postgres`, so no service can read its files.
- **The programs are in `/usr/lib/evcore`.** They are services, not commands.
- **It conflicts with the package `ocpp`.** Both run the same engine on the
  same ports.

## PostgreSQL in the package

- **We build it from source.** The distributions have older versions, and the
  engine needs 19. `packaging/postgresql/build.sh` pins the version and the
  commit.
- **One build for every distribution.** It needs only the C library, 2.34 or
  later. The build fails when a program needs a newer one.
- **The sort order is the built-in C.UTF-8.** An upgrade of the C library of
  the host cannot change it, so it cannot damage an index.
- **It is apart from a PostgreSQL of the host.** It has its own folder,
  `/opt/evcore/embedded/postgresql`, its own data in
  `/var/opt/evcore/postgresql/19`, and its own socket. It listens on no port.
- **No OpenSSL.** Nothing connects to it over a network. The programs of the
  engine bring their own TLS for a database on another host.
- **The operator tunes it** in `postgresql.conf` in the data folder. The
  settings that the package needs are in the service, and win.
- **Its security fixes are ours to ship.** The daily workflow fails when there
  is a later release of version 19.
- **Not there yet:** the move to PostgreSQL 20. It needs `pg_upgrade` with the
  programs of both versions, so the data folder has the version in its name.

## The CSMS

- **One program, `csms`.** Without arguments it brings its tables up to date
  and serves. With arguments it runs one command on the same database, such as
  `csms token list`. `evcore-csms` runs it with the settings of the package.
- **The engine asks, the CSMS decides.** The Decider answers for OCPP 1.6 and
  2.0.1 from one token table.
- **A failure is not an answer.** When the token table fails, the Decider
  returns an error and the engine applies the fallback of the specification.
- **No API without a login.** The API and the screens come with users and
  roles. Until then only the administrator of the host changes tokens, and the
  web site is one page without data.
- **Its tables are in the schema `csms`.** The migrations run at each start,
  one at a time under an advisory lock.

The Go module is in `backend/`:

| Package | What it holds |
| --- | --- |
| `cmd/csms` | The settings, the start, the stop and the token commands |
| `internal/token` | What a token is, and when it may charge |
| `internal/decider` | The answers to the engine, one package for each OCPP version |
| `internal/postgres` | The migrations and the queries. sqlc generates `gen` |
| `internal/web` | The answers to a browser |

## The web site

- **SvelteKit in strict TypeScript, in `frontend/`.** The build turns each
  page into static files. `csms` serves them from `/usr/share/evcore/web`, so
  the host needs no Node.
- **The files are apart from the program.** The Go code compiles and tests
  without Node, and the frontend without Go.
- **The browser runs only the scripts of the build.** Each page has a content
  security policy with the hash of its inline script, and loads nothing from
  another host.
- **It listens on `127.0.0.1:8081`** until it has a sign-in and TLS.
- **TypeScript stays at version 6** until typescript-eslint, which checks the
  code, supports 7.

## Next steps

Each step gives a package that installs and works.

1. The package, with the engine. Done.
2. The CSMS. Its token table, its Decider and the database in the package are
   done. So is the web site, with one page. Next: Keycloak in the package for
   users and roles, live sessions, an API and the screens.
3. Tariffs, and a charge detail record for each finished session.
4. The OCPI engine joins the package, and the CSMS gives it the locations,
   sessions, tariffs and records.
5. OCPP 2.1, when the engine serves it.
6. OpenADR and more protocols, one engine at a time.
