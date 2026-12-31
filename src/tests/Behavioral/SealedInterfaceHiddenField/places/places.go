// Package places: each place where a value converts to the interface.
package places

import (
	"fmt"

	"SealedInterfaceHiddenField/places/lib"
)

type U struct{ lib.Wrap }

func (U) m() string { return "main.m" }

type X struct{ lib.Wrap }
type G struct{ lib.Of[int] }
type W lib.Deep
type H struct{ I lib.I }

func n() U                   { return U{lib.NewWrap()} }
func ret() lib.I             { return n() }
func two() (U, error)        { return n(), nil }
func pair() (U, U)           { return n(), n() }
func pass() (lib.I, error)   { return two() }
func take(a, b lib.I) string { return lib.CallM(a) + lib.CallM(b) }
func many(is ...lib.I) (r string) {
	for _, i := range is {
		r += lib.CallM(i) + i.Name() + " "
	}
	return
}

type J interface {
	lib.I
	m() string
}

// Run runs it.
func Run() {
	u := n()
	fmt.Println(lib.CallM(u), lib.CallM(&u))
	var i lib.I = u
	fmt.Println(many(i, ret(), H{I: u}.I, lib.I(u)))
	i = &u
	fmt.Println(many(i, u, &u), many([]lib.I{u, u}...), many(map[string]lib.I{"a": u}["a"]))
	c := make(chan lib.I, 1)
	c <- u
	fmt.Println(many(<-c), i == lib.I(u), i == &u)
	f := func() lib.I { return u }
	i = f()
	fmt.Println(i == u, i == U{}, many(i))
	i, err := two()
	fmt.Println(many(i), err)
	var j, k lib.I = pair()
	fmt.Println(many(j, k), take(pair()))
	i, err = pass()
	fmt.Println(many(i), err)
	switch i {
	case u:
		fmt.Println("case")
	}
	switch u {
	case i:
		fmt.Println("tag")
	}
	m := map[lib.I]int{u: 1, &u: 2}
	fmt.Println(m[u], m[&u], len(m))
	delete(m, u)
	fmt.Println(len(m))
	s := append([]lib.I(nil), u)
	for _, i = range []U{u} {
	}
	fmt.Println(many(s...), many(i), lib.F(u), lib.F[U](u), lib.F(&u))
	fmt.Println(many(X{lib.NewWrap()}, lib.NewWrap(), &X{lib.NewWrap()}))
	var v lib.Valuer[int] = G{lib.Of[int]{V: 5}}
	_, ok := v.(lib.Counter)
	fmt.Println(v != nil, ok)
	v = lib.Of[int]{V: 6}
	fmt.Println(v == lib.Valuer[int](lib.Of[int]{V: 6}))
	g, o := &G{}, &lib.Of[int]{}
	lib.Put(g, 1)
	lib.Put(o, 2)
	fmt.Println(g.V, o.V)
	fmt.Println(lib.PutZero(g, 3), lib.PutZero(o, 4), g.V, o.V)
	lib.KeptPut[int, *G]{V: g}.Do(5)
	lib.KeptPut[int, *lib.Of[int]]{V: o}.Do(6)
	fmt.Println(g.V, o.V)
	var w lib.I = W{}
	fmt.Println(w != nil)
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(lib.CallM(w))
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(lib.CallM(U{}))
	}()
	var jj J = u
	fmt.Println(jj.Name(), lib.CallM(jj), jj.m(), u.m())
}
