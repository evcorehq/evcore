//go:build !unit && !integration

package certificate_test

import (
	"fmt"
	"os"
	"time"

	"github.com/evcorehq/evcore/backend/internal/certificate"
)

// Make the authority of a new installation, and the certificates of the gateway
// that the stations reach at a host. A second call replaces nothing.
func ExampleCreate() {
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
	// Output:
	// authority.crl
	// authority.crt
	// authority.key
	// gateway.crt
	// gateway.key
	// true
}
