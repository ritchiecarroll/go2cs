package main

import "fmt"

type hold[E any] struct {
	V E
	n int
}

func addressed[E any](a E) E {
	var v E = a
	p := &v
	return *p
}

func addressedStruct[E any](a E) hold[E] {
	var v hold[E] = hold[E]{V: a, n: 1}
	p := &v
	p.n++
	return *p
}

func captured[E any](a, b E) (out []E) {
	var v E = a
	func() { v = b }()
	return append(out, v)
}

func inferred[E any](a E) E {
	var v = a
	p := &v
	return *p
}

func two[E any](a, b E) []E {
	var v, w E = a, b
	p, q := &v, &w
	*p, *q = *q, *p
	return []E{v, w}
}

func core[E ~[2]int](a E) (E, E) {
	var v E = a
	p := &v[1]
	*p = 9
	return v, a
}

type box[E any] struct{ v E }

func (b box[E]) copied() E {
	var v E = b.v
	p := &v
	return *p
}

func main() {
	a, b := [2]int{1, 2}, [2]int{8, 9}
	fmt.Println(addressed(a), addressedStruct(a), captured(a, b), inferred(a), two(a, b))
	fmt.Println(core(a))
	fmt.Println(box[[2]int]{a}.copied(), addressed("s"), addressedStruct(7), captured(1, 2), two(1, 2))
}
