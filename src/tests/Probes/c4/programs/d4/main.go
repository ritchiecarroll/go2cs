package main

import "fmt"

type labeler interface{ Label() string }
type both interface {
	labeler
	Size() int
}
type narrow interface {
	both
	Label() string
}
type arr [2]int

func (t arr) Label() string { return fmt.Sprint("a", t[0], t[1]) }
func (t arr) Size() int     { return t[0] }

type holder[S narrow] struct{ v S }

func hold[S narrow](v S, change func(*S)) string {
	a := holder[S]{v}
	b := a
	change(&b.v)
	return a.v.Label() + b.v.Label()
}

func main() {
	fmt.Println(hold(arr{4, 5}, func(p *arr) { p[0] = 9 }))
	h := holder[arr]{arr{1, 2}}
	k := h
	k.v[0] = 7
	fmt.Println(h.v.Label(), k.v.Label())
}
