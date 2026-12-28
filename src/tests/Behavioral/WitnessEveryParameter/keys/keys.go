// Package keys: the same through funcs, slices and maps.
package keys

import (
	"errors"
	"fmt"
)

type encKey interface {
	Bytes() []byte
	Encapsulate() (shared, ct []byte)
}

type decKey[E encKey] interface {
	Bytes() []byte
	Decapsulate([]byte) ([]byte, error)
	EncapsulationKey() E
}

type E1 struct{ b []byte }
type D1 struct{ e *E1 }

func (e *E1) Bytes() []byte                        { return e.b }
func (e *E1) Encapsulate() (shared, ct []byte)     { return []byte("s"), []byte("c") }
func (d *D1) Bytes() []byte                        { return d.e.b }
func (d *D1) Decapsulate(b []byte) ([]byte, error) { return b, nil }
func (d *D1) EncapsulationKey() *E1                { return d.e }

type E2 struct{ n int }
type D2 struct{ n int }

func (e E2) Bytes() []byte                        { return []byte{byte(e.n)} }
func (e E2) Encapsulate() (shared, ct []byte)     { return []byte("2"), nil }
func (d D2) Bytes() []byte                        { return []byte{byte(d.n)} }
func (d D2) Decapsulate(b []byte) ([]byte, error) { return nil, errors.New("no") }
func (d D2) EncapsulationKey() E2                 { return E2{d.n + 1} }

func round[E encKey, D decKey[E]](gen func() (D, error), newE func([]byte) (E, error), newD func([]byte) (D, error)) string {
	d, err := gen()
	if err != nil {
		return err.Error()
	}
	ek := d.EncapsulationKey()
	s, ct := ek.Encapsulate()
	k, err := d.Decapsulate(ct)
	ek1, err1 := newE(ek.Bytes())
	d1, err2 := newD(d.Bytes())
	return fmt.Sprint(string(s), string(k), err, string(ek1.Bytes()), err1, string(d1.Bytes()), err2)
}

func bad[E encKey, D decKey[E]](d D, enc func(E) int, ds []D, m map[string]E) (E, []D) {
	m["x"] = d.EncapsulationKey()
	fmt.Println(enc(d.EncapsulationKey()), len(ds))
	return m["x"], append(ds, d)
}

func gen1() (*D1, error)          { return &D1{&E1{[]byte("k1")}}, nil }
func newE1(b []byte) (*E1, error) { return &E1{b}, nil }
func newD1(b []byte) (*D1, error) { return &D1{&E1{b}}, nil }

// Run runs it.
func Run() {
	fmt.Println(round(gen1, newE1, newD1))
	fmt.Println(round(func() (D2, error) { return D2{3}, nil }, func(b []byte) (E2, error) { return E2{int(b[0])}, nil }, func(b []byte) (D2, error) { return D2{int(b[0])}, nil }) != "")
	d, _ := gen1()
	m := map[string]*E1{}
	e, ds := bad(d, func(e *E1) int { return len(e.b) }, []*D1{d}, m)
	fmt.Println(e == d.e, len(ds), ds[1] == d, m["x"] == e)
	e2, _ := bad(D2{4}, func(e E2) int { return e.n }, nil, map[string]E2{})
	fmt.Println(e2)
}
