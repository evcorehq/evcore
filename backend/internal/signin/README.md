# signin

```go
import "github.com/evcorehq/evcore/backend/internal/signin"
```

Only this module can import this package.

Package signin signs users in. A [Service] serves the calls and pages to sign in
and out, and says who sent a request. It gives the browser only a random cookie,
and keeps a [Login] for it.

EVCore signs the users in itself, with the passwords of its [Accounts], or an
OpenID Connect provider does. Either one confirms the user of a login again from
time to time, so a user that is blocked there loses the access here too.

Another program sends a token instead of a cookie: see [NewToken]. With a
provider, it can also send an access token of the provider.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `PublicURL` | `string` | PublicURL is the address of the CSMS in the browser, without a path. |
| `Issuer` | `string` | Issuer is the address of the OpenID Connect provider. It is empty when EVCore signs the users in itself: then the other fields are not used. |
| `ClientID` | `string` |  |
| `ClientSecret` | `string` |  |
| `APIAudience` | `string` | APIAudience is the audience of the access tokens that other programs send. It must not be ClientID: the ID tokens have that one, and they pass through the browser. |

## Reference

| Name | What it is |
| --- | --- |
| [`Accounts`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Accounts) | Accounts are the people that EVCore signs in itself. |
| [`Attempt`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Attempt) | Attempt is a user who tries to sign in. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Config) | Config says who signs the users in. |
| [`Key`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Key) | Key finds a Login or a program. |
| [`NewToken`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#NewToken) | NewToken returns a random token for a program, and its key. |
| [`Login`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Login) | Login is one browser that a user signed in with. |
| [`Programs`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Programs) | Programs are the other programs that call the API. |
| [`Service`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Service) | Service signs users in and out. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#New) | New returns a service that keeps its data in stores. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Store) | Store keeps the logins. |
| [`Stores`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Stores) | Stores keep what the sign-in needs. |
| [`ErrSignedOut`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#ErrSignedOut) | ErrSignedOut reports that nobody is signed in with a cookie. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Accounts]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Accounts
[Login]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Login
[NewToken]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#NewToken
[Service]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Service
