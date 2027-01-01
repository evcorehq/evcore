# postgres

```go
import "github.com/evcorehq/evcore/backend/internal/postgres"
```

Only this module can import this package.

Package postgres keeps the data of the CSMS in PostgreSQL, in the schema csms.
The engine has its own tables in the same database.

[Migrate] makes the tables, and runs at each start. Then there is one type for
each kind of data, all built from the same connection: the tokens, the sites,
the sessions, the users, the programs, the roles, the logins, the certificates
and the audit log. Each one implements the store interface of the package that
uses it, such as signin.Store for [Logins].

The SQL is in the folder queries. The package gen has the code that sqlc makes
from it.

## Reference

| Name | What it is |
| --- | --- |
| [`Migrate`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Migrate) | Migrate brings the schema csms of db up to date with golang-migrate. |
| [`Accounts`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Accounts) | Accounts is the table of the people that EVCore signs in itself. |
| [`NewAccounts`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewAccounts) | NewAccounts returns the accounts of conn. |
| [`Audit`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Audit) | Audit is the record of the changes. |
| [`NewAudit`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewAudit) | NewAudit returns the record of conn. |
| [`Certificates`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Certificates) | Certificates is the last certificate of each station. |
| [`NewCertificates`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewCertificates) | NewCertificates returns the certificates in conn. |
| [`Logins`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Logins) | Logins is the table of the browsers that are signed in. |
| [`NewLogins`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewLogins) | NewLogins returns the login table of conn. |
| [`Programs`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Programs) | Programs is the table of the programs that call the API. |
| [`NewPrograms`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewPrograms) | NewPrograms returns the programs of conn. |
| [`Roles`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Roles) | Roles is the table of the roles that the operator defines, together with the built-in ones. |
| [`NewRoles`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewRoles) | NewRoles returns the roles of conn. |
| [`Sessions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Sessions) | Sessions is the table of the charging sessions. |
| [`NewSessions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewSessions) | NewSessions returns the session table of conn. |
| [`Sites`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Sites) | Sites is the table of the sites, and of the stations in them. |
| [`NewSites`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewSites) | NewSites returns the sites of conn. |
| [`Tokens`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Tokens) | Tokens is the token table. |
| [`NewTokens`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#NewTokens) | NewTokens returns the token table of conn. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Logins]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Logins
[Migrate]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres#Migrate
