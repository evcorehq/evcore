# api

```go
import "github.com/evcorehq/evcore/backend/internal/api"
```

Only this module can import this package.

Package api is the JSON API of the CSMS, for the web site and for other
programs. openapi.yaml is its contract.

A call needs a permission, which openapi.yaml names. A browser sends the cookie
of its login, and another program sends an access token. Every call that changes
something goes to the audit log, before it runs.

The API keeps the sites, the tokens, the sessions and the audit log in
PostgreSQL. It asks the OCPP engine for the stations and sends it the commands.
The users are at the sign-in provider, which has its own pages for them.

## Reference

| Name | What it is |
| --- | --- |
| [`NewHandler`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/api#NewHandler) | NewHandler answers the paths under Prefix. |
| [`Users`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/api#Users) | Users says who sends a request. |
| [`Prefix`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/api#Prefix) | Prefix is the path that every call starts with. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/api).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
