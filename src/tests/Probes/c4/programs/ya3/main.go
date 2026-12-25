package main

import "fmt"

type base interface{ Size() int }
type labeler interface{ Label() string }
type narrow interface {
	base
	labeler
}
type obj struct{ n int }

func (t obj) Label() string { return fmt.Sprint("o", t.n) }
func (t obj) Size() int     { return t.n }

type holder[S narrow] struct {
	v S
	F func(S) *holder[S]
}

func (g holder[S]) Say() string { v := g.v; return v.Label() }

func copies[S narrow](v S) string {
	a := holder[S]{v: v}
	b := a
	m := map[int]holder[S]{1: b}
	c := m[1]
	switch x := any(c).(type) {
	case holder[S]:
		return x.Say()
	}
	return "no"
}

func main() { fmt.Println(copies(obj{4})) }
