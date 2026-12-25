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

func wrap[S both](v S) string {
	type loc struct{ h holder[S] }
	l := loc{holder[S]{v}}
	return l.h.v.Label()
}

func main() { fmt.Println(wrap(tag("a"))) }
