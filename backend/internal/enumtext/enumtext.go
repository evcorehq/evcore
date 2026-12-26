// Package enumtext returns the words that the OCPP 2.0.1 specification uses
// for the values of its enumerations.
package enumtext

import (
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Of returns the word of the specification for value, or an empty text when
// it has none.
func Of(value protoreflect.Enum) string {
	found := value.Descriptor().Values().ByNumber(value.Number())
	if found == nil {
		return ""
	}

	text, ok := proto.GetExtension(found.Options(), types.E_SpecValue).(string)
	if !ok {
		return ""
	}

	return text
}
