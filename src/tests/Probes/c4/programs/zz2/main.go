package main

import "fmt"

type labeler interface{ Label() string }
type both interface {
	labeler
	Size() int
}
type tag string

func (t tag) Label() string { return "<" + string(t) + ">" }
func (t tag) Size() int     { return len(t) }

type holder[S labeler] struct{ v S }

func (g holder[S]) Say() string { v := g.v; return v.Label() }

func (g *holder[S]) Set(v S) *holder[S] { g.v = v; return g }

func kind[S labeler](v any) string {
	switch x := v.(type) {
	case holder[S]:
		return "h " + x.Say()
	case *holder[S]:
		return "*h " + x.Say()
	}
	return "no"
}

func main() {
	h := holder[tag]{"a"}
	fmt.Println(kind[tag](h), kind[tag](&h), kind[tag](1))
}
