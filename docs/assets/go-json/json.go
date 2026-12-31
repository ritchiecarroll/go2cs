// Copyright © 2026 The go2cs Authors. All rights reserved.
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// Package json gives the part of github.com/goccy/go-json's API that encoding/json can answer, over encoding/json.
//
// go2cs cannot convert go-json. A program that uses it converts with this module in its place:
//
//	replace github.com/goccy/go-json => ./go-json
//
// What is not here (the context functions, colors, field queries, paths, and the options Colorize, Debug, DebugWith,
// DebugDOT, DisableNormalizeUTF8 and DecodeFieldPriorityFirstWin) stops the build where a program uses it.
package json

import (
	"bytes"
	"encoding/json"
	"io"
)

type (
	Marshaler             = json.Marshaler
	Unmarshaler           = json.Unmarshaler
	Delim                 = json.Delim
	Token                 = json.Token
	Number                = json.Number
	RawMessage            = json.RawMessage
	InvalidUTF8Error      = json.InvalidUTF8Error
	InvalidUnmarshalError = json.InvalidUnmarshalError
	MarshalerError        = json.MarshalerError
	SyntaxError           = json.SyntaxError
	UnmarshalFieldError   = json.UnmarshalFieldError
	UnmarshalTypeError    = json.UnmarshalTypeError
	UnsupportedTypeError  = json.UnsupportedTypeError
	UnsupportedValueError = json.UnsupportedValueError
)

// Decoder reads JSON values from a stream.
type Decoder struct{ *json.Decoder }

// Encoder writes JSON values to a stream.
type Encoder struct {
	*json.Encoder
	keepHTML bool
}

// EncodeOption is what an EncodeOptionFunc sets.
type EncodeOption struct{ keepHTML bool }

// EncodeOptionFunc is an option of MarshalWithOption and EncodeWithOption.
type EncodeOptionFunc func(*EncodeOption)

// DecodeOption is what a DecodeOptionFunc sets.
type DecodeOption struct{}

// DecodeOptionFunc is an option of UnmarshalWithOption and DecodeWithOption.
type DecodeOptionFunc func(*DecodeOption)

// UnorderedMap allows a map's keys in any order; encoding/json writes them sorted.
func UnorderedMap() EncodeOptionFunc { return func(*EncodeOption) {} }

// DisableHTMLEscape writes <, > and & as they are.
func DisableHTMLEscape() EncodeOptionFunc { return func(o *EncodeOption) { o.keepHTML = true } }

// DecodeNoCopyString allows a decoded string to share the input; encoding/json copies it.
func DecodeNoCopyString() DecodeOptionFunc { return func(*DecodeOption) {} }

func NewDecoder(r io.Reader) *Decoder { return &Decoder{json.NewDecoder(r)} }

func NewEncoder(w io.Writer) *Encoder { return &Encoder{Encoder: json.NewEncoder(w)} }

func (d *Decoder) DecodeWithOption(v any, _ ...DecodeOptionFunc) error { return d.Decode(v) }

func (e *Encoder) EncodeWithOption(v any, options ...EncodeOptionFunc) error {
	if encodeOption(options).keepHTML && !e.keepHTML {
		e.Encoder.SetEscapeHTML(false)
		defer e.Encoder.SetEscapeHTML(true)
	}

	return e.Encode(v)
}

// SetEscapeHTML says whether <, > and & are written as \u003c, \u003e and \u0026, as they are by default.
func (e *Encoder) SetEscapeHTML(on bool) {
	e.keepHTML = !on
	e.Encoder.SetEscapeHTML(on)
}

func Marshal(v any) ([]byte, error) { return json.Marshal(v) }

func MarshalNoEscape(v any) ([]byte, error) { return json.Marshal(v) }

func MarshalOf[T any](v T, options ...EncodeOptionFunc) ([]byte, error) {
	return MarshalWithOption(v, options...)
}

func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return json.MarshalIndent(v, prefix, indent)
}

func MarshalWithOption(v any, options ...EncodeOptionFunc) ([]byte, error) {
	return marshal(v, "", "", options)
}

func MarshalIndentWithOption(v any, prefix, indent string, options ...EncodeOptionFunc) ([]byte, error) {
	return marshal(v, prefix, indent, options)
}

func Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

func UnmarshalNoEscape(data []byte, v any, _ ...DecodeOptionFunc) error {
	return json.Unmarshal(data, v)
}

func UnmarshalOf[T any](data []byte, v *T, _ ...DecodeOptionFunc) error {
	return json.Unmarshal(data, v)
}

func UnmarshalWithOption(data []byte, v any, _ ...DecodeOptionFunc) error {
	return json.Unmarshal(data, v)
}

func Compact(dst *bytes.Buffer, src []byte) error { return json.Compact(dst, src) }

func HTMLEscape(dst *bytes.Buffer, src []byte) { json.HTMLEscape(dst, src) }

func Indent(dst *bytes.Buffer, src []byte, prefix, indent string) error {
	return json.Indent(dst, src, prefix, indent)
}

func Valid(data []byte) bool { return json.Valid(data) }

func encodeOption(options []EncodeOptionFunc) (option EncodeOption) {
	for _, set := range options {
		set(&option)
	}

	return option
}

func marshal(v any, prefix, indent string, options []EncodeOptionFunc) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(!encodeOption(options).keepHTML)
	encoder.SetIndent(prefix, indent)

	if err := encoder.Encode(v); err != nil {
		return nil, err
	}

	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}
