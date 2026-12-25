# Design of evcore

## Goal

One package installs everything an operator needs to run charging stations.
Each component can be replaced.

## Rules

- This repository imports no engine package in its own code. A program here
  talks to the engines through their public APIs.
- Each engine is its own product and runs without `evcore`.
- `go.mod` pins the version of each engine program in the package, with a
  `tool` line. To ship a new version, change it there.
- PostgreSQL 19 is not in the package. Otherwise each PostgreSQL security fix
  would need a release of `evcore`. The `ocpp` package makes the same choice
  ([ADR 0035](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0035-linux-packages.md)).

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
  to PostgreSQL through the local socket without a password.
- **The programs are in `/usr/lib/evcore`.** They are services, not commands.
- **It conflicts with the package `ocpp`.** Both run the same engine on the
  same ports.

## The CSMS

- **One program, `csms`.** Without arguments it brings its tables up to date
  and serves. With arguments it runs one command on the same database, such as
  `csms token list`. `evcore-csms` runs it with the settings of the package.
- **The engine asks, the CSMS decides.** The Decider answers for OCPP 1.6 and
  2.0.1 from one token table.
- **A failure is not an answer.** When the token table fails, the Decider
  returns an error and the engine applies the fallback of the specification.
- **No API without a login.** The API and the web UI come with users and
  roles. Until then only the administrator of the host changes tokens.
- **Its tables are in the schema `csms`.** The migrations run at each start,
  one at a time under an advisory lock.

| Package | What it holds |
| --- | --- |
| `cmd/csms` | The settings, the start, the stop and the token commands |
| `internal/token` | What a token is, and when it may charge |
| `internal/decider` | The answers to the engine, one package for each OCPP version |
| `internal/postgres` | The migrations and the queries. sqlc generates `gen` |

## Next steps

Each step gives a package that installs and works.

1. The package, with the engine. Done.
2. The CSMS. Its token table and its Decider are done. Next: users with a
   login and roles, stations, live sessions, an API and a web UI.
3. Tariffs, and a charge detail record for each finished session.
4. The OCPI engine joins the package, and the CSMS gives it the locations,
   sessions, tariffs and records.
5. OCPP 2.1, when the engine serves it.
