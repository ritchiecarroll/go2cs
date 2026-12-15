// PromotedThroughHiddenEmbed guards a call, from another package, of an exported method promoted through an
// UNEXPORTED embedded interface (github.com/ugorji/go/codec's Decoder{decoderI}, called by gin's msgpack binding,
// atlas class #9). The call hopped through the embedded field, `x.decoderI.Decode(o)`, which is internal to the
// declaring assembly (CS0122); the struct's own promoted member is what the call binds.
package main

import (
	"fmt"

	"PromotedThroughHiddenEmbed/codec"
)

// gin's binding/msgpack.go: the comma-ok error of a call on a returned pointer.
func decodeMsgPack(s string, obj any) error {
	if err := codec.NewDecoderString(s).Decode(obj); err != nil {
		return err
	}
	return nil
}

// gin's render/msgpack.go: the call's result returned directly.
func encodeMsgPack(out *string, v any) error {
	return codec.NewEncoder(out).Encode(v)
}

// A pointer variable, a value copy, and a method value.
func forms(s string) int {
	d := codec.NewDecoderString(s)
	var x string
	d.MustDecode(&x)
	value := *d
	f := value.NumBytesRead
	return f() + len(x)
}

// A method value through a pointer, assigned and passed: Go saves the interface value when the method value is made.
func methodValues(s string) (string, error) {
	d := codec.NewDecoderString(s)
	decode := d.Decode
	var x string
	if err := decode(&x); err != nil {
		return "", err
	}
	return x, apply(d.Decode, 1)
}

func apply(f func(any) error, v any) error { return f(v) }

// This package's own interface, met by the Decoder through the hidden embed: by value and by pointer.
type decoder interface{ Decode(v any) error }

func asInterface(s string) (string, string, error, error) {
	p := codec.NewDecoderString(s)
	var byPointer decoder = p
	var byValue decoder = *p
	var x, y string
	errPointer := byPointer.Decode(&x)
	errValue := byValue.Decode(&y)
	return x, y, errPointer, errValue
}

func main() {
	var s string
	fmt.Println(decodeMsgPack("hello", &s), s)
	fmt.Println(decodeMsgPack("hello", 42))
	var out string
	fmt.Println(encodeMsgPack(&out, 17), out)
	fmt.Println(forms("abc"))
	fmt.Println(codec.NewDecoderString("").Bytes())
	fmt.Println(methodValues("mv"))
	fmt.Println(asInterface("if"))
}
