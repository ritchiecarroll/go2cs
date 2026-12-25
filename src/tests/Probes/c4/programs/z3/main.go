package main

import "fmt"

type labeler interface{ Label() string }
type obj struct{ n int }

func (t *obj) Label() string { return fmt.Sprint("o", t.n) }

type holder[S labeler] struct{ v S }

func wrap[S labeler](v S) string {
	type loc struct{ h holder[S] }
	l := loc{holder[S]{v}}
	return l.h.v.Label()
}

func main() { fmt.Println(wrap(&obj{1})) }
