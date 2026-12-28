# keycloak

```go
import "github.com/evcorehq/evcore/backend/internal/keycloak"
```

Only this module can import this package.

Package keycloak manages the users of EVCore in the Keycloak of the package. It
signs in as the program csms, which may manage users and roles, but is no
administrator of Keycloak.

Keycloak keeps the users, their passwords and the names of their roles. EVCore
keeps what each role allows, in the package user. A [Directory] therefore
creates a role in Keycloak without its permissions.

## Reference

| Name | What it is |
| --- | --- |
| [`Created`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/keycloak#Created) | Created is a new user. |
| [`Directory`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/keycloak#Directory) | Directory is the users of a realm. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/keycloak#New) | New returns the users of the realm evcore in the Keycloak at address, such as <http://127.0.0.1:8083/auth>. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/keycloak).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Directory]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/keycloak#Directory
