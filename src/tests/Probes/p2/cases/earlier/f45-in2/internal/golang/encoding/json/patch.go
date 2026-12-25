package kjson

import gojson "encoding/json"

type RawMessage = gojson.RawMessage

type Marshaler interface {
	MarshalJSON() ([]byte, error)
}

var _ Marshaler = (*RawMessage)(nil)

func Wrap(m RawMessage) Marshaler { return &m }
