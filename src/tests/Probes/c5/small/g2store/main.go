package main

import (
	"fmt"
	"slices"
	"sync/atomic"
)

type S struct{ K [2]int }

func set[T any](p *T, v T) { *p = v }
func fill[T any](s []T, v T) {
	for i := range s {
		s[i] = v
	}
}

type Box[T any] struct{ V T }

func main() {
	es := [][2]int{{1, 2}, {3, 4}}
	s := es[0][:]
	fill(es, [2]int{8, 9})
	fmt.Println("fill", es, s)
	es = [][2]int{{1, 2}, {3, 4}}
	s = es[0][:]
	slices.Reverse(es)
	fmt.Println("reverse", es, s)
	es = [][2]int{{3, 4}, {1, 2}}
	s = es[0][:]
	slices.SortFunc(es, func(a, b [2]int) int { return a[0] - b[0] })
	fmt.Println("sort", es, s)
	es = [][2]int{{1, 2}, {3, 4}}
	s = es[0][:]
	slices.Insert(es[:1], 0, [2]int{7, 7})
	fmt.Println("insert", es, s)
	es = [][2]int{{1, 2}, {3, 4}}
	p := &es[0]
	fill(es, [2]int{8, 9})
	fmt.Println("whole pointer", *p, p[1])
	st := S{[2]int{1, 2}}
	k := &st.K
	set(&st, S{[2]int{8, 9}})
	fmt.Println("struct field", st, *k)
	a := [2]int{1, 2}
	q := &a
	set(&a, [2]int{8, 9})
	fmt.Println("var pointer", a, *q)
	f := func() [2]int { return a }
	set(&a, [2]int{5, 5})
	fmt.Println("closure", a, f())
	var ap atomic.Pointer[[2]int]
	ap.Store(&a)
	fmt.Println(*ap.Load())
}
