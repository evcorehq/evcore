# station

```go
import "github.com/evcorehq/evcore/backend/internal/station"
```

Only this module can import this package.

Package station reads and changes the charging stations, which the OCPP engine
keeps. A station has the same form for every OCPP version.

Nothing about a station is in the database of the CSMS, except its site and its
certificate. A [Directory] asks the engine each time. The engine tells the
password of a station only once, when it makes it, so [Directory.Create] and
[Directory.Secure] return it.

## Reference

| Name | What it is |
| --- | --- |
| [`Boot`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Boot) | Boot is what a station says about itself when it starts. |
| [`Connector`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Connector) | Connector is a connector with the last status that the station reported. |
| [`Directory`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Directory) | Directory is the stations of an engine. |
| [`NewDirectory`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#NewDirectory) | NewDirectory returns the stations of the engine that conn reaches. |
| [`Page`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Page) | Page is a part of the stations. |
| [`Password`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Password) | Password is a password that the engine made, in the form of each OCPP version. |
| [`Security`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Security) | Security is how a station proves who it is. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Station) | Station is a charging station. |
| [`Subject`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Subject) | Subject is what the certificate of a station with security profile 3 has. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Directory.Create]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Directory.Create
[Directory.Secure]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Directory.Secure
[Directory]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/station#Directory
