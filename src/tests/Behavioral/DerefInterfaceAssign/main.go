// DerefInterfaceAssign guards a store of a concrete value into an INTERFACE slot through a star-deref whose operand is
// not a plain identifier: `*((*I)(p)) = v` (the unsafe-write idiom), `*(p) = v`, `*f() = v`. The converter read the
// target's interface-ness from getIdentifier, which yields nil for a paren or call operand, so the value skipped the
// interface conversion and its implement record was never minted: json-iterator's extension_tests
// `*((*MyInterface)(ptr)) = MyString(...)` (CS0029), and a pointer implementer here (CS0266).
package main

import (
	"fmt"
	"unsafe"
)

type Greeter interface {
	Hello() string
}

type MyString string

func (ms MyString) Hello() string { return "str:" + string(ms) }

// code is converted to Greeter ONLY through the deref below, so nothing else mints its record.
type code int

func (c code) Hello() string { return fmt.Sprint("code:", int(c)) }

type node struct{ n int }

func (p *node) Hello() string { return fmt.Sprint("node:", p.n) }

var slot Greeter

func slotPtr() *Greeter { return &slot }

func main() {
	var g Greeter

	// The unsafe-write idiom, value implementer and pointer implementer.
	ptr := unsafe.Pointer(&g)
	*((*Greeter)(ptr)) = MyString("unsafe")
	fmt.Println(g.Hello())

	*((*Greeter)(ptr)) = code(3)
	fmt.Println(g.Hello())

	*((*Greeter)(ptr)) = &node{7}
	fmt.Println(g.Hello())

	// A parenthesized plain pointer: the same blind spot without unsafe.
	p := &g
	*(p) = MyString("paren")
	fmt.Println(g.Hello())

	// A call result.
	*slotPtr() = MyString("call")
	fmt.Println(slot.Hello())

	// An interface-typed RHS: no second wrap.
	var other Greeter = MyString("iface")
	*(p) = other
	fmt.Println(g.Hello())

	// Control: an empty-interface target.
	var a any
	*(*any)(unsafe.Pointer(&a)) = MyString("any")
	fmt.Println(a.(Greeter).Hello())
}
