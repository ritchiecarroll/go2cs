// A pointer to a struct read through unsafe.Pointer as a pointer to a type defined over another struct of the same fields, one of
// which holds a pointer: golang.org/x/tools reads its own term as a go/types.Term this way.
package main

import (
	"fmt"
	"go/types"
	"unsafe"
)

type namer interface{ Name() string }

type label string

func (l label) Name() string { return string(l) }

type term struct {
	tilde bool
	typ   namer
	next  *term
}

type other struct {
	tilde bool
	typ   namer
	next  *term
}

type Other other

type Again Other

type held struct{ o Other }

func (o *Other) Name() string { return fmt.Sprint(o.tilde, " ", o.typ.Name(), " ", o.next != nil) }

func (a *Again) flip() { a.tilde = !a.tilde }

type libTerm struct {
	tilde bool
	typ   types.Type
}

func main() {
	t := &term{true, label("x"), &term{}}
	o := (*Other)(unsafe.Pointer(t))
	fmt.Println(o.Name(), o.next == t.next)

	t.typ = label("y")
	fmt.Println(o.Name(), (*o).tilde)
	o.typ, o.next = label("z"), nil
	fmt.Println(t.typ.Name(), t.next == nil)

	(*Again)(unsafe.Pointer(t)).flip()
	fmt.Println(t.tilde, o.tilde, (*held)(unsafe.Pointer(t)).o.typ.Name())

	back := (*term)(unsafe.Pointer(&Other{typ: label("back")}))
	fmt.Println(back.typ.Name(), back.tilde)

	terms := []term{{typ: label("a")}, {typ: label("b"), tilde: true}}
	fmt.Println((*Other)(unsafe.Pointer(&terms[1])).Name())

	lib := (*types.Term)(unsafe.Pointer(&libTerm{true, types.Typ[types.Int]}))
	fmt.Println(lib, lib.Tilde(), lib.Type() == types.Typ[types.Int])
}
