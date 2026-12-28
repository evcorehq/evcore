# access

```go
import "github.com/evcorehq/evcore/backend/internal/access"
```

Only this module can import this package.

Package access says what the user who sends a request may do.

The sign-in knows who the user is and the names of their roles. EVCore keeps
what each role allows. A [Service] puts the two together, at each request, so a
change of a role counts at once. The package signin has the [SignIn], and the
package postgres has the [Roles].

## Reference

| Name | What it is |
| --- | --- |
| [`Roles`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#Roles) | Roles are the roles that EVCore knows. |
| [`Service`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#Service) | Service is a SignIn that also knows the permissions. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#New) | New returns a service that finds the permissions of a user in roles. |
| [`SignIn`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#SignIn) | SignIn says who sends a request, and has the pages to sign in and out. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Roles]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#Roles
[Service]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#Service
[SignIn]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/access#SignIn
