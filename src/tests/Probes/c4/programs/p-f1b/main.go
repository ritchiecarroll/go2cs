package main

import "fmt"

type Gen[E any] struct {
	V    E
	Rows []struct{ F6 int }
}

type Plain struct{ Rows []struct{ F6 int } }

func kind(v any) {
	switch r := v.(type) {
	case []struct{ F6 int }:
		fmt.Println("rows", len(r), r[0].F6)
	default:
		fmt.Println("default")
	}
}

func (g Gen[E]) Own() any { return g.Rows }

func gf[E any](e E) any { return []struct{ F6 int }{{4}} }

func main() {
	g := Gen[int]{V: 1, Rows: []struct{ F6 int }{{1}}}
	kind(g.Rows)
	kind(g.Own())
	s := Gen[string]{Rows: g.Rows}
	kind(s.Rows)
	kind(Plain{Rows: g.Rows}.Rows)
	kind(gf("x"))
	g.Rows = append(g.Rows, struct{ F6 int }{9})
	kind(g.Rows)
}
