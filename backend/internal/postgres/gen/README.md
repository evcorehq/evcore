# gen

```go
import "github.com/evcorehq/evcore/backend/internal/postgres/gen"
```

Only this module can import this package.

Package gen has the queries of the CSMS as Go functions. sqlc makes it from the
SQL in the folders queries and migrations of the package postgres.

Do not change the other files by hand: change the SQL and run sqlc, as sqlc.yaml
says. Only the package postgres uses this one, and turns its rows into the types
of the other packages.

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/postgres/gen).
This package is part of [`backend`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
