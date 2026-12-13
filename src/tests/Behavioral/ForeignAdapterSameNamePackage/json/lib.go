// Package json plays sigs.k8s.io/json's internal encoding/json: a package that shares its NAME with
// the standard library package it imports. It aliases the standard RawMessage and declares its own
// Marshaler, which the standard package also declares under the same name.
//
// The standard package records its own `*RawMessage -> Marshaler` adapter. A converter that keys the
// foreign-adapter lookup on the interface's package NAME cannot tell this package's Marshaler from the
// standard one, so it binds the standard adapter here, where the target is the local interface.
package json

import gojson "encoding/json"

// RawMessage is the standard type, reached through an alias (the client-go spelling).
type RawMessage = gojson.RawMessage

// Marshaler has the standard Marshaler's method set and name, but it is a different interface.
type Marshaler interface {
	MarshalJSON() ([]byte, error)
}

// The pointer conversion to the LOCAL interface, as the upstream file asserts it.
var _ Marshaler = (*RawMessage)(nil)

// Encode takes the local interface.
func Encode(m Marshaler) string {
	b, err := m.MarshalJSON()

	if err != nil {
		return "error: " + err.Error()
	}

	return string(b)
}

// FromPointer converts a pointer to the foreign type into the local interface.
func FromPointer(r *RawMessage) Marshaler { return r }

// FromValue converts a value of the foreign type into the local interface.
func FromValue(r RawMessage) Marshaler { return r }
