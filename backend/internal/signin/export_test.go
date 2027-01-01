//go:build !functional && !integration

package signin

import "encoding/json"

// ErrRoles is the error of RolesIn.
var ErrRoles = errRoles

// RolesIn gives the unit tests readRoles.
func RolesIn(name string, claim json.RawMessage) ([]string, error) {
	return readRoles(name, claim)
}
