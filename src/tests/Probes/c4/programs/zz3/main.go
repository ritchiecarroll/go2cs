package main

import "fmt"

type narrow interface {
	Label() string
	comparable
}
type tag string

func (t tag) Label() string { return "<" + string(t) + ">" }

type holder[S narrow] struct{ v S }

func (g holder[S]) Say() string { v := g.v; return v.Label() }

func (g *holder[S]) Set(v S) *holder[S] { g.v = v; return g }

func kind[S narrow](v any) string {
	switch x := v.(type) {
	case holder[S]:
		return "h " + x.Say()
	}
	return "no"
}

func main() { fmt.Println(kind[tag](holder[tag]{"a"}), kind[tag](1)) }
