// Package proxied: the same as type arguments.
package proxied

import (
	"fmt"

	"SealedInterfaceHiddenField/proxied/lib"
)

type U struct{ lib.T }
type D lib.T
type B struct{ lib.Box[string] }

func own[X lib.I](x X) string { return lib.Two(x, x) }

// Run runs it.
func Run() {
	b := &lib.Box[int]{V: 3}
	fmt.Println(lib.GetX[int](b), lib.GetX[int](*b), lib.Get[int](b), lib.Get[int](*b))
	h := lib.Holder[int, *lib.Box[int]]{X: b}
	b.V = 4
	fmt.Println(h.Ask(), lib.Holder[int, lib.Box[int]]{X: *b}.Ask())
	t := lib.NewT("t")
	u := U{t}
	d := D(t)
	fmt.Println(lib.Two(t, t), lib.Two(&t, &t), lib.Two(u, u), lib.Two(&u, &u), lib.Two(d, d), lib.Two(&d, &d))
	fmt.Println(own(u), own(&u), own(&d))
	var s lib.Set[*U]
	fmt.Println(s.Add(&u).Add(&U{lib.NewT("v")}).All())
	bb := &B{lib.Box[string]{V: "b"}}
	fmt.Println(lib.Two(bb, bb), lib.Two(*bb, *bb), lib.Holder[string, *B]{X: bb}.Ask())
}
