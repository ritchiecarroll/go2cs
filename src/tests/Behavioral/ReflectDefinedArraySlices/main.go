package main

import (
	"fmt"
	"reflect"
)

type hash [4]byte
type octet byte
type octets [4]octet
type matrix [2][3]int
type hashes [2]hash
type words [3]string
type none [0]int
type raw []byte

type header struct {
	Number int
	Parent hash
	Plain  [4]byte
}

// try runs f and prints the panic it stops with, which recover must be able to catch.
func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()
	f()
}

// at is the addressable variable p points to.
func at(p any) reflect.Value { return reflect.ValueOf(p).Elem() }

func main() {
	// Slice, Slice3 and Bytes share the variable's storage, whether it was written before or not.
	h := hash{1, 2, 3, 4}
	s := at(&h).Slice(1, 3)
	s.Index(0).SetUint(20)
	fmt.Println("slice", h, s, s.Len(), s.Cap(), s.Type())

	var zero hash
	z := at(&zero).Slice(0, 2)
	z.Index(1).SetUint(7)
	fmt.Println("slice of a zero variable", zero, z)

	var full hash
	f := at(&full).Slice3(1, 2, 3)
	f.Index(0).SetUint(9)
	f = reflect.Append(f, reflect.ValueOf(byte(8)))
	fmt.Println("slice3", full, f, f.Len(), f.Cap())

	var viaBytes hash
	n := copy(at(&viaBytes).Bytes(), "abcd")
	fmt.Println("bytes", n, viaBytes)
	b := at(&viaBytes).Bytes()
	viaBytes[0] = 'z'
	fmt.Println("bytes sees the variable", string(b), len(b), cap(b))

	// The array a call is handed through Interface.
	var filled hash
	copy(at(&filled).Slice(0, 4).Interface().([]byte), "wxyz")
	fmt.Println("interface", string(filled[:]))

	// A struct's field.
	var hd header
	copy(at(&hd).Field(1).Bytes(), "pare")
	at(&hd).Field(1).Slice(2, 4).Index(0).SetUint('R')
	copy(at(&hd).Field(2).Bytes(), "plai")
	fmt.Println("field", hd)

	// An element of a slice, and of a defined array.
	list := make([]hash, 3)
	lv := reflect.ValueOf(list)
	copy(lv.Index(1).Bytes(), "elem")
	lv.Index(2).Slice3(1, 3, 4).Index(1).SetUint(5)
	fmt.Println("element", list)
	var pair hashes
	copy(at(&pair).Index(1).Bytes(), "pair")
	inner := at(&pair).Slice(0, 1)
	copy(inner.Index(0).Bytes(), "zero")
	fmt.Println("element of an array", pair, inner.Type())

	// A new one, and one behind an interface.
	p := reflect.New(reflect.TypeOf(hash{}))
	copy(p.Elem().Bytes(), "newh")
	fmt.Println("new", p.Elem().Interface().(hash), *p.Interface().(*hash))

	// A copy of the variable stays apart.
	before := viaBytes
	copy(at(&viaBytes).Bytes(), "ABCD")
	fmt.Println("copy", before, viaBytes)

	// Other element types.
	var os octets
	copy(at(&os).Bytes(), "octe")
	at(&os).Slice(0, 1).Index(0).SetUint(1)
	fmt.Println("defined element", os, at(&os).Slice(0, 1).Type())
	var ws words
	at(&ws).Slice(1, 3).Index(1).SetString("last")
	fmt.Printf("strings %q\n", ws)
	var m matrix
	row := at(&m).Slice(1, 2)
	row.Index(0).Index(2).SetInt(6)
	row.Index(0).Slice(0, 1).Index(0).SetInt(4)
	fmt.Println("nested", m, row.Type(), row)
	var e none
	fmt.Println("empty", at(&e).Slice(0, 0).Len(), at(&e).Slice3(0, 0, 0).Cap(), at(&e).Slice(0, 0).Type())

	// Len, Cap and Index.
	var l hash
	at(&l).Index(3).SetUint(3)
	fmt.Println("len", at(&l).Len(), at(&l).Cap(), at(&l).Index(3), l, reflect.ValueOf(l).Len())
	count := 0
	for i, v := range at(&l).Seq2() {
		count += int(i.Int()) * int(v.Uint())
	}
	fmt.Println("seq2", count)

	// SetBytes is for a slice only, a defined one included.
	var r raw
	at(&r).SetBytes([]byte("raw"))
	at(&r).Slice(1, 2).Index(0).SetUint('A')
	fmt.Println("setbytes", string(r))

	try("setbytes", func() { at(&h).SetBytes([]byte("x")) })
	try("slice past the end", func() { at(&h).Slice(1, 5) })
	try("slice backwards", func() { at(&h).Slice(3, 2) })
	try("slice3 past the end", func() { at(&h).Slice3(0, 1, 5) })
	try("slice not addressable", func() { reflect.ValueOf(h).Slice(0, 1) })
	try("slice3 not addressable", func() { reflect.ValueOf(h).Slice3(0, 1, 1) })
	try("bytes not addressable", func() { reflect.ValueOf(h).Bytes() })
	try("bytes of strings", func() { at(&ws).Bytes() })
	try("index past the end", func() { at(&h).Index(4) })
	fmt.Println("after", h)
}
