# certificate

```go
import "github.com/evcorehq/evcore/backend/internal/certificate"
```

Only this module can import this package.

Package certificate gives the stations their certificates, for the OCPP security
profile 3. The authority that signs them is the one of the package ([Create]),
or one of the operator.

A station asks for its certificate itself (OCPP 1.6 Security Whitepaper and OCPP
2.0.1 Part 2, use cases A02 and A03). The [Issuer] checks the request and
answers it, and asks each station for a new request before its certificate ends.

## Example

Make the authority of a new installation, and the certificates of the gateway
that the stations reach at a host. A second call replaces nothing.

```go
folder, err := os.MkdirTemp("", "authority")
if err != nil {
    fmt.Println(err)

    return
}

defer func() { _ = os.RemoveAll(folder) }()

err = certificate.Create(folder, "ocpp.example.com", time.Now())
if err != nil {
    fmt.Println(err)

    return
}

files, err := os.ReadDir(folder)
if err != nil {
    fmt.Println(err)

    return
}

for _, file := range files {
    fmt.Println(file.Name())
}

err = certificate.Create(folder, "ocpp.example.com", time.Now())
fmt.Println(err != nil)
```

Output:

```text
authority.crl
authority.crt
authority.key
gateway.crt
gateway.key
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Create`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Create) | Create writes a new authority to the folder, and certificates for the gateway that the stations reach at host. |
| [`Certificate`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Certificate) | Certificate is what the CSMS keeps of a certificate that a station accepted. |
| [`Issuer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Issuer) | Issuer gives the stations their certificates. |
| [`NewIssuer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#NewIssuer) | NewIssuer returns an Issuer that signs with authority, and reaches the stations through engine. |
| [`Protocol`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Protocol) | Protocol is the subprotocol of an OCPP version. |
| [`OCPP16`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#OCPP16) | The versions with stations that ask for a certificate. |
| [`OCPP201`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#OCPP201) | The versions with stations that ask for a certificate. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Store) | Store keeps the last certificate of each station. |
| [`AuthorityFile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#AuthorityFile) |  |
| [`AuthorityKeyFile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#AuthorityKeyFile) |  |
| [`RevocationFile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#RevocationFile) | RevocationFile is the revocation list of the authority, which the gateway needs to trust the stations (OCPP 2.0.1 and 2.1, A00.FR.705). |
| [`GatewayFile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#GatewayFile) | GatewayFile has the certificates of the gateway. |
| [`GatewayKeyFile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#GatewayKeyFile) | GatewayKeyFile has their secrets. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Create]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Create
[Issuer]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/certificate#Issuer
