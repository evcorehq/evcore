# test-sign-in

```sh
go install github.com/evcorehq/evcore/backend/scripts/test-sign-in@latest
```

Command test-sign-in signs a user in at EVCore, the way a browser does, and
prints what the web site knows about them. It is only for the package test, so
it is not in the package.

usage: test-sign-in -password \<password> \[-new-password \<password>\]

The new password answers the page of Keycloak that asks for one.

This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
