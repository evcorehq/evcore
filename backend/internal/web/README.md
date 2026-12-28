# web

```go
import "github.com/evcorehq/evcore/backend/internal/web"
```

Only this module can import this package.

Package web answers the browser: the files of the frontend, the JSON API, the
sign-in and the Keycloak of the package.

Everything has one address, so the browser needs no other host and the site
needs no Node. The files of the frontend are static: the program serves them
from its own folder, and the site gets its data from the API.

## Reference

| Name | What it is |
| --- | --- |
| [`NewHandler`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/web#NewHandler) | NewHandler answers the browser. |
| [`SignIn`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/web#SignIn) | SignIn says who sends a request, and has the pages to sign in and out. |
| [`Users`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/web#Users) | Users says who sends a request. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/web).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
