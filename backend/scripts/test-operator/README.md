# test-operator

```sh
go install github.com/evcorehq/evcore/backend/scripts/test-operator@latest
```

Command test-operator gives a conformance test the operator API that it needs to
create tokens, in the form of reference-csms. The API of the CSMS has another
form and needs a sign-in, so this program runs the command evcore-csms for each
request. It is only for the package test, so it is not in the package.

```text
PUT /tokens/{id} {"status":"Accepted|Blocked","groupId":"FLEET"}
```

usage: test-operator \[-listen address\]

This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
