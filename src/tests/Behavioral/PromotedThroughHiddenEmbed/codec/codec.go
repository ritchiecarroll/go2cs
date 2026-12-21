// Package codec mirrors github.com/ugorji/go/codec: exported structs whose exported methods are promoted from an
// UNEXPORTED embedded interface.
package codec

import "fmt"

type decoderI interface {
	Decode(v any) error
	MustDecode(v any)
	NumBytesRead() int
	isBytes() bool
}

type encoderI interface {
	Encode(v any) error
	MustEncode(v any)
}

type Decoder struct{ decoderI }

type Encoder struct{ encoderI }

type decImpl struct{ src string }

func (d *decImpl) Decode(v any) error {
	if p, ok := v.(*string); ok {
		*p = d.src
		return nil
	}
	return fmt.Errorf("cannot decode into %T", v)
}

func (d *decImpl) MustDecode(v any) {
	if err := d.Decode(v); err != nil {
		panic(err)
	}
}

func (d *decImpl) NumBytesRead() int { return len(d.src) }
func (d *decImpl) isBytes() bool     { return false }

type encImpl struct{ out *string }

func (e *encImpl) Encode(v any) error { *e.out = fmt.Sprint(v); return nil }
func (e *encImpl) MustEncode(v any)   { _ = e.Encode(v) }

// Handle reaches the hidden interface through a hidden STRUCT embed first: Handle{decHolder{decoderI}}.
type Handle struct{ decHolder }

type decHolder struct{ decoderI }

func NewDecoderString(s string) *Decoder { return &Decoder{&decImpl{src: s}} }

func NewHandle(s string) *Handle { return &Handle{decHolder{&decImpl{src: s}}} }

func NewEncoder(out *string) *Encoder { return &Encoder{&encImpl{out: out}} }

// Bytes calls a promoted method from INSIDE the package, where the embedded field is reachable.
func (d *Decoder) Bytes() bool { return d.isBytes() }
