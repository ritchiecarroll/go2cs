package main

import (
	"fmt"

	"DefinedOverPointerTypeArg/lib"
)

type Tl struct{ N int }

// own is this package's generic struct.
type own[T any] struct {
	Val T
	Tag string
}

// Defined types over instantiations of a generic struct. The type argument is a POINTER in the first two; the rest
// are controls.
type Defined lib.Box[*Tl]

type OverOwn own[*Tl]

type OverInt lib.Box[int]

type OverValue own[Tl]

type OverSlice lib.Box[[]*Tl]

func main() {
	var d Defined
	d.Tag = "l"
	d.Val = &Tl{3}
	d.Val.N++
	fmt.Println(d.Tag, d.Val.N)

	var o OverOwn
	o.Tag = "o"
	o.Val = &Tl{4}
	p := &o
	p.Val.N += 10
	fmt.Println(o.Tag, o.Val.N, p.Tag)

	var oi OverInt
	oi.Tag = "i"
	oi.Val = 5
	var ov OverValue
	ov.Val.N = 6
	ov.Tag = "v"
	var os OverSlice
	os.Val = append(os.Val, &Tl{7})
	os.Tag = "s"
	fmt.Println(oi.Tag, oi.Val, ov.Tag, ov.Val.N, os.Tag, os.Val[0].N)

	// The defined type converts back to the instantiation it is defined over.
	b := lib.Box[*Tl](d)
	fmt.Println(b.Tag, b.Val.N)
}
