// Package dotted names dot's System and Microsoft through a dot import.
package dotted

import (
	"fmt"

	. "TypeNamedSystem/dot"
)

type named interface{ Name() string }

type upper interface{ Up() }

type wide struct {
	*Inner
	f func(Microsoft) func()
}

type Inner struct{ sys Microsoft }

func (i *Inner) Run(f func(int) string) (string, error) { return f(i.sys(3).N), nil }

func Values() {
	m := Microsoft(func(n int) (r System) { r.N = n; return })
	var n named = m
	fmt.Println(n.Name())
	w := wide{&Inner{m}, func(m Microsoft) func() { return func() { fmt.Println(m(9).N) } }}
	fmt.Println(w.Run(func(n int) string { return fmt.Sprint("run ", n) }))
	w.f(m)()
	x := m(4)
	var u upper = &x
	u.Up()
	fmt.Println(x.N, x)
}
