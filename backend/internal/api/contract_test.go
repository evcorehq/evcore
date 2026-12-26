//go:build !functional && !integration

package api

import (
	"maps"
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// Each call is in the contract with the same name, and the other way round.
func TestContract_HasEveryCall(t *testing.T) {
	t.Parallel()

	document, err := openapi3.NewLoader().LoadFromData(contract)
	if err != nil {
		t.Fatal(err)
	}

	err = document.Validate(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	promised := map[string]string{}

	for path, item := range document.Paths.Map() {
		for method, described := range item.Operations() {
			promised[method+" "+path] = described.OperationID
		}
	}

	served := map[string]string{}
	for _, called := range new(handler).operations() {
		served[called.route] = called.name
	}

	if !maps.Equal(served, promised) {
		t.Errorf("served %v, promised %v", served, promised)
	}
}

func TestOperation_Changes(t *testing.T) {
	t.Parallel()

	for _, called := range new(handler).operations() {
		read := called.route[:len(http.MethodGet)] == http.MethodGet
		if called.changes() == read {
			t.Errorf("%s: changes = %v", called.route, called.changes())
		}
	}
}
