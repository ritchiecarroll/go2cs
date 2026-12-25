package main

import (
	"fmt"

	"example.com/x3/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

type ptag struct{ n int }

func (t *ptag) Label() string { return fmt.Sprint("ptag", t.n) }
func (t *ptag) Size() int     { return t.n }

func show[S lib.Both](s ...S) {
	p, q := lib.Pile(s...), lib.Stack(s...)
	fmt.Println(p.Total(), len(p.S), q.Total(), lib.NewYard(s...).Total())
	text, h := lib.Heap(s...)
	fmt.Println(text, lib.IsHeap[S](h))
}

func main() {
	show(tag{1}, tag{2})
	show(&ptag{3}, &ptag{4})
	show[lib.Both](tag{5}, &ptag{6})
	p := lib.Pile(tag{8})
	p = lib.Pile(tag{9})
	fmt.Println(p.Total())
}
