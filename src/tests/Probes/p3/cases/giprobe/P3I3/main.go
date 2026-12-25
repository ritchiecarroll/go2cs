// P3I3 is crypto/mlkem's test shape in one package: an unexported generic interface over a method constraint, and an
// unexported generic function whose second parameter is constrained by that interface at the first.
package main

import (
	"bytes"
	"fmt"
)

type encapKey interface {
	Bytes() []byte
	Encapsulate() (k, c []byte)
}

type decapKey[E encapKey] interface {
	Bytes() []byte
	EncapsulationKey() E
}

type encKey struct{ b []byte }

func (e *encKey) Bytes() []byte              { return e.b }
func (e *encKey) Encapsulate() (k, c []byte) { return e.b[:1], e.b[1:] }

type decKey struct {
	b  []byte
	ek *encKey
}

func (d *decKey) Bytes() []byte             { return d.b }
func (d *decKey) EncapsulationKey() *encKey { return d.ek }

func generateKey() (*decKey, error) {
	return &decKey{b: []byte{1, 2}, ek: &encKey{b: []byte{3, 4}}}, nil
}

func newEncapKey(b []byte) (*encKey, error) {
	return &encKey{b: append([]byte(nil), b...)}, nil
}

func newDecapKey(b []byte) (*decKey, error) {
	return &decKey{b: append([]byte(nil), b...), ek: &encKey{b: []byte{9, 8}}}, nil
}

func roundTrip[E encapKey, D decapKey[E]](name string, generate func() (D, error), newEncap func([]byte) (E, error), newDecap func([]byte) (D, error)) {
	dk, err := generate()
	if err != nil {
		fmt.Println(name, "generate:", err)
		return
	}
	ek := dk.EncapsulationKey()
	k, c := ek.Encapsulate()
	ek1, err := newEncap(ek.Bytes())
	if err != nil {
		fmt.Println(name, "newEncap:", err)
		return
	}
	dk1, _ := newDecap(dk.Bytes())
	fmt.Println(name, dk.Bytes(), ek.Bytes(), ek1.Bytes(), k, c, bytes.Equal(ek.Bytes(), ek1.Bytes()))
	fmt.Println(name, dk1.Bytes(), dk1.EncapsulationKey().Bytes(), bytes.Equal(dk.EncapsulationKey().Bytes(), dk1.EncapsulationKey().Bytes()))
}

func main() {
	roundTrip("round trip", generateKey, newEncapKey, newDecapKey)
}
