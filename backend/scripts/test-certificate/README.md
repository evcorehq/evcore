# test-certificate

```sh
go install github.com/evcorehq/evcore/backend/scripts/test-certificate@latest
```

Command test-certificate is a station of OCPP 1.6 that gets a certificate. It
connects with security profile 2, asks for a certificate, and writes the one
that comes, with its key, to station.crt and station.key. It is only for the
package test, so it is not in the package.

usage: test-certificate -password HEX -authority FILE -folder FOLDER

This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
