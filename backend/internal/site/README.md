# site

```go
import "github.com/evcorehq/evcore/backend/internal/site"
```

Only this module can import this package.

Package site holds the places where the stations are.

A [Site] has the fields that OCPI needs of a location: a full address, the
coordinates and the time zone. [Site.Validate] checks them, so that a site can
later go to a roaming partner as it is.

## Example

Check a site before it is stored. The error names the first wrong field.

```go
const latitude, longitude = 40.4168, -3.7038

var depot site.Site

depot.Name = "Depot"
depot.Address = "Calle Mayor 1"
depot.PostalCode = "28013"
depot.City = "Madrid"
depot.Country = "ESP"
depot.TimeZone = "Europe/Madrid"
depot.Latitude = latitude
depot.Longitude = longitude
fmt.Println(depot.Validate())

depot.Country = "Spain"
err := depot.Validate()
fmt.Println(errors.Is(err, site.ErrInvalid), err)
```

Output:

```text
<nil>
true invalid site: country needs three capital letters, such as ESP
```

## Reference

| Name | What it is |
| --- | --- |
| [`Site`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site#Site) | Site is a place with stations. |
| [`ErrNotFound`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site#ErrNotFound) | ErrNotFound reports that no site has the given id. |
| [`ErrInvalid`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site#ErrInvalid) | ErrInvalid reports a site that breaks a rule. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Site.Validate]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site#Site.Validate
[Site]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/site#Site
