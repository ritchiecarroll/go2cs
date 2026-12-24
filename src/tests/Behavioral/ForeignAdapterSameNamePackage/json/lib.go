// Package json plays sigs.k8s.io/json's internal encoding/json: a package that shares its NAME with
// the standard library package it imports. It aliases the standard RawMessage and declares its own
// Marshaler, which the standard package also declares under the same name.
//
// The standard package records its own `*RawMessage -> Marshaler` adapter. A converter that keys the
// foreign-adapter lookup on the interface's package NAME cannot tell this package's Marshaler from the
// standard one, so it binds the standard adapter here, where the target is the local interface.
package json

import (
	gojson "encoding/json"
	"encoding/xml"
)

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

// Text is this package's own type. Its pointer is converted to both interfaces named Marshaler, so the standard one's
// adapter takes the package name, `json_`, and this package's own keeps the short one.
type Text struct{ s string }

func (t *Text) MarshalJSON() ([]byte, error) { return []byte(`"` + t.s + `"`), nil }

// Upper is a value converted to both.
type Upper string

func (u Upper) MarshalJSON() ([]byte, error) { return []byte(`"` + string(u) + `!"`), nil }

// Own returns this package's Marshaler and Standard the standard library's, from the same two types.
func Own(s string) (Marshaler, Marshaler) { return &Text{s}, Upper(s) }

func Standard(s string) (gojson.Marshaler, gojson.Marshaler) { return &Text{s}, Upper(s) }

// Both is converted to two imported interfaces named Marshaler and to none of this package's own, as
// k8s.io/component-base/cli/flag converts its *StringSlice to Go's flag.Value and to pflag's Value.
type Both struct{ s string }

func (b *Both) MarshalJSON() ([]byte, error) { return []byte(`"` + b.s + `"`), nil }

func (b *Both) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(b.s, start)
}

func BothJSON(s string) gojson.Marshaler { return &Both{s} }

func BothXML(s string) xml.Marshaler { return &Both{s} }
