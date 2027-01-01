# test-provider

```sh
go install github.com/evcorehq/evcore/backend/scripts/test-provider@latest
```

Command test-provider is an OpenID Connect provider for the package test. It
asks for no password, so it is not in the package.

```text
PUT /user   {"name":"ana","roles":["admin"]}  the user of the next sign-in
POST /token/program  the same                 a token for the API
```

usage: test-provider \[-listen address\]

This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
