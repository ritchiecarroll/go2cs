// Package held: a struct over a hidden interface, embedded, defined over and converted here.
package held

import (
	"fmt"

	"SealedInterfaceHiddenField/held/lib"
)

type U struct{ lib.T }
type D lib.T
type E D
type V struct{ D }
type P struct{ *D }
type HU struct{ lib.H[int] }

func (U) m() string { return "mine" }

// Run runs it.
func Run() {
	u := U{lib.NewT("x")}
	fmt.Println(lib.CallM(u), u.m())
	fmt.Println(lib.CallM(lib.NewT("y")))
	fmt.Println(lib.CallM(&u))
	fmt.Println(lib.CallM(D(lib.NewT("z"))))
	d := D(lib.NewT("z"))
	fmt.Println(lib.CallM(&d), lib.CallM(E(d)), lib.CallM(V{d}), lib.F(d), lib.CallM(P{&d}))
	fmt.Println(lib.Get[int](lib.NewH(4)), lib.Get[int](HU{lib.NewH(5)}))
	fmt.Println(lib.F(u))
	var v any = u
	i, ok := v.(lib.I)
	fmt.Println(ok, ok && lib.CallM(i) == "a.x")
}
