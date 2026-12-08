// ForeignUnexportedPtrEmbed guards a method promoted through a FOREIGN UNEXPORTED POINTER embed. lib's
// `Outer{base; *obj}` promotes `(*obj).IncO`; main is another package, so the field `obj` is internal to lib's
// assembly:
//   - a call spelled through the field (`o.obj.Value.IncO()`) is CS0122. Outer and obj share a package, so lib's
//     generator emitted Outer's public forwarder, and the call goes through the outer value or box.
//   - a VALUE interface holding a copy of Outer forwards to that `[GoCopyBound] this ref Outer` forwarder from a
//     readonly field (CS1620). It forwards through a copy, which carries the same *obj, so the write lands where
//     Go's does: the original and the copy both read the increment.
//
// The exported pointer embed (Wrap{*Obj}) is the control, called directly and through a value interface.
package main

import (
	"fmt"

	"ForeignUnexportedPtrEmbed/lib"
)

type Incer interface{ IncO() }

type Ner interface {
	IncN()
	N() int
}

func main() {
	o := lib.New()
	o.IncB()
	o.IncO()
	o.IncO()

	p := &o
	p.IncO()
	fmt.Println(o.B(), o.O())

	c := o
	var i Incer = c
	i.IncO()
	fmt.Println(o.O(), c.O())

	w := lib.NewWrap()
	w.IncN()

	var n Ner = w
	n.IncN()
	fmt.Println(w.N(), n.N())
}
