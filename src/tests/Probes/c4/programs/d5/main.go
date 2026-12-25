package main

import "fmt"

type labeler interface{ Label() string }
type both interface {
	labeler
	Size() int
}
type narrow interface {
	both
	labeler
}
type obj struct{ n int }

func (t obj) Label() string { return fmt.Sprint("a", t.n) }
func (t obj) Size() int     { return t.n }

type holder[S narrow] struct{ v S }

func kind[S both](v any) string { return "x" }

func show[S narrow](v any) string {
	if h, ok := v.(holder[S]); ok {
		g := h
		return g.v.Label()
	}
	return "no"
}

func main() { fmt.Println(show[obj](holder[obj]{obj{3}})) }
