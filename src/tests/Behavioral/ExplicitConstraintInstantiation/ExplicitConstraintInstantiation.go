package main

import (
	"fmt"

	"ExplicitConstraintInstantiation/lib"
)

type item struct{ s string }

func (i *item) Name() string { return i.s }

// viaGeneric's T appears in no parameter or result: only a written instantiation names it.
func viaGeneric[T lib.Namer]() string {
	var z []T
	return lib.Walk(z) + "|via|" + fmt.Sprintf("%T", z)
}

func Anon() struct{ X int } { return struct{ X int }{7} }

func Rows() []struct{ R int } { return []struct{ R int }{{8}} }

func Nested() struct{ In struct{ N int } } {
	var v struct{ In struct{ N int } }
	v.In.N = 9
	return v
}

func main() {
	xs := []*item{{"a"}, {"b"}}

	// A written instantiation of a callee that reaches N only inside []N.
	fmt.Println(lib.Walk[*item](nil))
	fmt.Println(lib.Walk[*item](xs))
	fmt.Println(lib.Walk(xs))

	// A written instantiation of a callee that reaches T directly.
	fmt.Println(lib.One[*item](xs[0]))

	// A type parameter no argument reaches, called and taken as a value.
	fmt.Println(viaGeneric[*item]())
	f := viaGeneric[*item]
	fmt.Println(f())

	// Exported functions whose results mention anonymous structs.
	fmt.Println(Anon().X)
	fmt.Println(Rows()[0].R, Nested().In.N)
	b, _ := lib.Both()
	fmt.Println(lib.Pair().A, lib.Rows()[0].R, lib.Ptr().P, lib.Keyed()["k"].K, b.B, lib.Shared().Q, lib.Mentions().In)

	widened()
	zeroValues()
}
