# signin

```go
import "github.com/evcorehq/evcore/backend/internal/signin"
```

Only this module can import this package.

Package signin signs users in with OpenID Connect. The program does the sign-in,
not the page: it keeps the tokens of the provider, and gives the browser only a
random cookie.

A [Service] serves the pages to sign in and out, and says who sent a request. A
person has a [Login], which the provider confirms again from time to time, so a
user that is blocked there loses the access here too. Another program sends an
access token of the provider instead of a cookie.

The provider is any OpenID Connect provider. [Config] says where its tokens have
the roles.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `PublicURL` | `string` | PublicURL is the address of the CSMS in the browser, without a path. |
| `Issuer` | `string` | Issuer is the address of the provider in its tokens. Without one, nobody can sign in. |
| `ProviderAddress` | `string` | ProviderAddress is the host and the port of a provider on this host, without TLS. It is empty for one that this program reaches at Issuer. |
| `ClientID` | `string` |  |
| `ClientSecret` | `string` |  |
| `APIAudience` | `string` | APIAudience is the audience of the access tokens that other programs send. It must not be ClientID: the ID tokens have that one, and they pass through the browser. |
| `RolesClaim` | `string` | RolesClaim is the claim with the roles of a user: a list, or an object with a name for each role. By default that is "roles", and also "realm_access", where Keycloak puts them in an access token. |
| `Scopes` | `string` | Scopes is what the sign-in asks for, with spaces between. By default that is "openid profile". |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Config) | Config says who signs the users in. |
| [`Key`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Key) | Key finds a Login. |
| [`Login`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Login) | Login is one browser that a user signed in with. |
| [`Service`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Service) | Service signs users in and out. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#New) | New returns a service that keeps its logins in store. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Store) | Store keeps the logins. |
| [`ErrSignedOut`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#ErrSignedOut) | ErrSignedOut reports that nobody is signed in with a cookie. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Config]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Config
[Login]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Login
[Service]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/signin#Service
