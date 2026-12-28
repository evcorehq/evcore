# audit

```go
import "github.com/evcorehq/evcore/backend/internal/audit"
```

Only this module can import this package.

Package audit holds the record of who changed what.

The API writes an [Entry] before it runs a [Change], and adds the status of the
answer after it. An entry with status 0 is thus a change that did not end: the
program stopped, or still works on it. The package postgres stores the entries.

## Reference

| Name | What it is |
| --- | --- |
| [`Change`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/audit#Change) | Change is what a user asked for. |
| [`Entry`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/audit#Entry) | Entry is a change in the record. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/audit).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `pkgreadme`._

[Change]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/audit#Change
[Entry]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/audit#Entry
