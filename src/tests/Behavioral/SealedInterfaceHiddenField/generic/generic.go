// Package generic: signatures that name the type parameters of an embedded generic type.
package generic

import (
	"fmt"

	"SealedInterfaceHiddenField/generic/lib"
)

type U struct{ lib.Box[int] }
type PU struct{ *lib.Box[string] }
type GU[T any] struct {
	lib.Box[T]
	n int
}
type H struct{ lib.Hid[string, int] }
type D struct{ lib.Deep[string] }
type P struct{ lib.Pair[string, []int] }
type own struct{ x int }
type O struct{ lib.Box[own] }
type R struct{ lib.Box[int] }

func (R) g() int { return -1 }

type GH[T any] struct{ lib.Hol[T] }
type GP[A comparable, B any] struct{ lib.Pair[A, []B] }
type GF[T any] struct {
	lib.Box[bool]
	t T
}

func viaT[T any](a, b T) (string, T) {
	g := &GU[T]{lib.Box[T]{V: a}, 1}
	return lib.Run[T](g, b), g.V
}

func more() {
	fmt.Println(viaT("a", "b"))
	fmt.Println(lib.Run[string](&GU[string]{lib.Box[string]{V: "q"}, 1}, "r"))
	fmt.Println(lib.Get[int](GH[int]{lib.NewHol(8)}), lib.Get[int](&GH[int]{lib.NewHol(9)}))
	f := lib.Get[func(string) ([]int, bool)](&GP[string, int]{lib.Pair[string, []int]{K: "k", V: []int{1}}})
	fmt.Println(f("j"))
	fmt.Println(lib.Get[bool](&GF[bool]{lib.Box[bool]{V: true}, false}), lib.Get[bool](&GF[int]{lib.Box[bool]{V: true}, 1}))
	fmt.Println(lib.Get[bool](GF[string]{lib.Box[bool]{V: true}, ""}))
}

// Run runs it.
func Run() {
	more()
	u := &U{lib.Box[int]{V: 3}}
	fmt.Println(lib.Run[int](u, 7), u.V)
	fmt.Println(lib.Get[int](u), lib.Get[int](*u))
	p := PU{&lib.Box[string]{V: "s"}}
	fmt.Println(lib.Run[string](p, "t"), p.V)
	g := &GU[bool]{lib.Box[bool]{V: true}, 1}
	fmt.Println(lib.Run[bool](g, false), g.V)
	fmt.Println(lib.Get[int](H{lib.NewHid("a", 9)}), lib.Get[string](D{lib.NewDeep("deep")}))
	f := lib.Get[func(string) ([]int, bool)](P{lib.Pair[string, []int]{K: "k", V: []int{1}}})
	fmt.Println(f("k"))
	fmt.Println(lib.Get[own](O{lib.Box[own]{V: own{4}}}))
	r := R{lib.Box[int]{V: 5}}
	fmt.Println(lib.Get[int](r), r.g(), lib.GetX[int](u), lib.GetX[int](r))
}
