# password

```go
import "github.com/evcorehq/evcore/backend/internal/password"
```

Only this module can import this package.

Package password makes, checks and hashes the passwords of the users.

A hash is Argon2id with a salt of its own, in the PHC format, so a later version
can change the cost and still read the old hashes. [Hash] and [Matches] each
take some tens of milliseconds and 19 MiB of memory: a caller that answers the
network limits how many run at once.

## Reference

| Name | What it is |
| --- | --- |
| [`Hash`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#Hash) | Hash returns the hash of text, with a new salt. |
| [`Matches`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#Matches) | Matches reports whether hash is the one of text. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#New) | New returns a random password. |
| [`Validate`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#Validate) | Validate reports whether the user with the name can choose text. |
| [`ErrWeak`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#ErrWeak) | ErrWeak reports a password that a user cannot choose. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Hash]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#Hash
[Matches]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/password#Matches
