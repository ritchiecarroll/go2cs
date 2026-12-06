// ReflectNewAtSharedAddress: reflect.NewAt over a pointer that a container and its first element or field share.
//
// Go gives an array and its element 0 (a struct and its field 0) one address. Taking the inner value's address
// first must not change what a later reflect.NewAt of the CONTAINER's type at that address names.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type S struct {
	A int8
	B int16
	C string
}

type W struct {
	X int32
	Y int32
	Z [2]int32
}

func arrayElements() {
	typ := reflect.TypeOf([4]bool{})
	p := reflect.New(typ)
	tok := p.UnsafePointer()

	for i := 0; i < 4; i++ {
		ep := reflect.NewAt(typ, tok).Elem().Index(i).Addr().UnsafePointer()
		*(*bool)(ep) = i != 2
	}

	fmt.Println("array:", p.Elem().Interface())
}

func structFields() {
	typ := reflect.TypeOf(S{})
	p := reflect.New(typ)
	p.Elem().Set(reflect.ValueOf(S{A: 1, B: 2, C: "c"}))
	tok := p.UnsafePointer()

	field := func(i int) unsafe.Pointer {
		return reflect.NewAt(typ, tok).Elem().Field(i).Addr().UnsafePointer()
	}

	a := *(*int8)(field(0))
	b := *(*int16)(field(1))
	c := *(*string)(field(2))
	fmt.Println("read:", a, b, c)

	*(*int16)(field(1)) = 20
	*(*string)(field(2)) = "cc"
	fmt.Println("written:", p.Elem().Interface())
}

func fieldAtOffset() {
	typ := reflect.TypeOf(S{})
	p := reflect.New(typ)
	p.Elem().Set(reflect.ValueOf(S{A: 3, B: 4, C: "d"}))
	tok := p.UnsafePointer()

	// Field 0's address first, so the base address now also names field A.
	_ = p.Elem().Field(0).Addr().UnsafePointer()

	off := unsafe.Offsetof(S{}.B)
	bv := reflect.NewAt(reflect.TypeOf(int16(0)), unsafe.Add(tok, off)).Elem()
	fmt.Println("offset read:", bv.Int())

	bv.SetInt(40)
	fmt.Println("offset written:", p.Elem().Interface())
}

// An offset that lands inside an array field: Z[1].
func offsetIntoArrayField() {
	typ := reflect.TypeOf(W{})
	p := reflect.New(typ)
	p.Elem().Set(reflect.ValueOf(W{X: 5, Y: 6, Z: [2]int32{7, 8}}))
	tok := p.UnsafePointer()

	_ = p.Elem().Field(0).Addr().UnsafePointer()

	yv := reflect.NewAt(reflect.TypeOf(int32(0)), unsafe.Add(tok, unsafe.Offsetof(W{}.Y))).Elem()
	fmt.Println("array field offset read:", yv.Int())
	yv.SetInt(60)

	zv := reflect.NewAt(reflect.TypeOf(int32(0)), unsafe.Add(tok, unsafe.Offsetof(W{}.Z)+4)).Elem()
	zv.SetInt(80)
	fmt.Println("array field offset written:", p.Elem().Interface())
}

// The same shared address read through a typed conversion of the number rather than reflect.NewAt: Go's
// (*T)(p) and (*T)(unsafe.Add(p, off)) after a reflect-minted pointer to field 0 or element 0.
func typedConversions() {
	typ := reflect.TypeOf(S{})
	p := reflect.New(typ)
	p.Elem().Set(reflect.ValueOf(S{A: 9, B: 10, C: "e"}))
	tok := p.UnsafePointer()

	_ = p.Elem().Field(0).Addr().UnsafePointer()

	s := (*S)(tok)
	fmt.Println("typed base read:", s.A, s.B, s.C)
	s.C = "ee"

	b := (*int16)(unsafe.Add(tok, unsafe.Offsetof(S{}.B)))
	fmt.Println("typed offset read:", *b)
	*b = 100

	c := (*string)(unsafe.Pointer(uintptr(tok) + unsafe.Offsetof(S{}.C)))
	fmt.Println("typed number read:", *c)
	*c = "eee"
	fmt.Println("typed written:", p.Elem().Interface())

	atyp := reflect.TypeOf([4]bool{})
	ap := reflect.New(atyp)
	atok := ap.UnsafePointer()
	_ = ap.Elem().Index(0).Addr().UnsafePointer()

	*(*bool)(unsafe.Add(atok, 2)) = true
	arr := (*[4]bool)(atok)
	arr[3] = true
	fmt.Println("typed array:", *arr, ap.Elem().Interface())
}

func main() {
	arrayElements()
	structFields()
	fieldAtOffset()
	offsetIntoArrayField()
	typedConversions()
}
