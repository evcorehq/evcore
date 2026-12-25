# Design of evcore

## Goal

One package installs everything an operator needs to run charging stations.
Each component can be replaced.

## Rules

- This repository imports no engine package in its own code. A program here
  talks to the engines through their public APIs.
- Each engine is its own product and runs without `evcore`.
- `go.mod` pins the version of each program in the package, with a `tool`
  line. To ship a new version, change it there.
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
  csms -- "Command, Data" --> core
```

- **One settings file.** `/etc/evcore/evcore.env` holds the settings of every
  service. The programs already read environment variables.
- **One database.** The engine and the CSMS share the database `evcore`. The
  CSMS keeps its tables in a schema of its own.
- **One secret.** The install makes a random API token. The CSMS gets it, and
  the gateway does not.
- **One user.** The services run as the system user `evcore`, which signs in
  to PostgreSQL through the local socket without a password.
- **The programs are in `/usr/lib/evcore`.** They are services, not commands.
- **The service is `evcore-csms`, not `evcore-reference-csms`.** The name stays
  when another program takes its place.
- **It conflicts with the package `ocpp`.** Both run the same engine on the
  same ports.

## Next steps

Each step gives a package that installs and works.

1. The package, with the reference CSMS. This is the state today.
2. The CSMS of this repository replaces the reference CSMS: operator login,
   stations, tokens, live sessions and a web UI.
3. Tariffs, and a charge detail record for each finished session.
4. The OCPI engine joins the package, and the CSMS gives it the locations,
   sessions, tariffs and records.
5. OCPP 2.1, when the engine serves it.
