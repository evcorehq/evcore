# backend

The Go module of EVcore: the Charging Station Management System (CSMS).

[`cmd/csms`](cmd/csms/README.md) is the program. It answers the business
questions of the OCPP engine, keeps the charging sessions, and serves the API and
the web site. It keeps its data in PostgreSQL and its users in Keycloak.

## Packages

| Packages | What they do |
| --- | --- |
| [`web`](internal/web/README.md), [`api`](internal/api/README.md) | Answer the browser and other programs |
| [`signin`](internal/signin/README.md), [`access`](internal/access/README.md), [`user`](internal/user/README.md), [`keycloak`](internal/keycloak/README.md) | Say who sends a request, and what they may do |
| [`decider`](internal/decider/README.md), [`token`](internal/token/README.md) | Tell the engine which tokens may charge |
| [`session`](internal/session/README.md) | Make charging sessions from the events of the engine |
| [`station`](internal/station/README.md), [`site`](internal/site/README.md) | Hold the stations and the places where they are |
| [`certificate`](internal/certificate/README.md) | Give the stations their certificates |
| [`audit`](internal/audit/README.md) | Record who changed what |
| [`postgres`](internal/postgres/README.md) | Store all of it |

## Work on it

Run `make help` in this folder to list the commands. `make check` runs what CI
checks, and needs Docker. [AGENTS.md](../AGENTS.md) has the rules of the
repository, and [the design](../docs/design.md) explains the choices.
