// Package funcs: a generic type of another package at a func type.
package funcs

import (
	"fmt"

	"WitnessEveryParameter/funcs/lib"
	"WitnessEveryParameter/funcs/lib2"
)

type H func(string) string

func (H) Name() string { return "H" }

type F func() int

func (f F) Do() int { return f() * 2 }

type both struct {
	m *lib.Mux[H]
	p lib.Pool[F]
}

// Run runs it.
func Run() {
	var m lib.Mux[H]
	m.Add(func(s string) string { return s + "!" })
	fmt.Println(m.Run("x"))
	var q *lib.Mux[H] = lib.NewMux[H]()
	q.Add(func(s string) string { return s + "?" }).Add(nil)
	b := both{q, lib.Put(F(func() int { return 4 }))}
	b.m = lib.NewMux(H(func(s string) string { return "n" + s }))
	fmt.Println(b.m.Run("y"), b.p.Go())
	var u *lib.Mux[lib.Up] = lib.Ups
	fmt.Println(u.Run("a"))
	u = lib.Of(func(s string) string { return "o" + s })
	fmt.Println(u.Run("b"))
	u = lib2.Mux(func(s string) string { return "m" + s })
	u.Add(func(s string) string { return "2" + s })
	fmt.Println(u.Run("c"))
	u = lib.NewMux[lib.Up]()
	fmt.Println(u.Run("d") == "")
	var g lib.Pool[lib2.G] = lib2.Pool(5)
	g = lib.Pool[lib2.G](g)
	fmt.Println(g.Go(), lib.Do([]lib2.G{func() int { return 1 }}), lib.Do([]F{func() int { return 1 }, func() int { return 2 }}))
	fmt.Println(lib.RunIt(lib.SF(func() int { return 1 })), lib.Keep[lib.SF]{func() int { return 2 }}.Run())
	func() {
		defer func() { fmt.Println(recover() != nil) }()
		q.Run("nil")
	}()
}
