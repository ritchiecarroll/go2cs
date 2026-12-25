package main

import "fmt"

func oneLine[T any](v T) T { p := new(T); *p = v; return *p }

func ptr[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func lines[T any](v T) T {
	p := new(T)
	*p = v
	return *p
}

func cmp[T comparable](v T) bool {
	p := new(T)
	*p = v
	return *p == v
}

func plain(v int) int {
	p := new(int)
	*p = v
	return *p
}

func ret[T any](v T) (T, *T) {
	p := new(T)
	*p = v
	q := *p
	return q, p
}

type box[T any] struct{ v T }

func (b *box[T]) set(v T) T {
	p := &b.v
	*p = v
	n := new(box[T])
	n.v = v
	*b = *n
	return n.v
}

func fill[T any](ps []*T, v T) {
	for i := range ps {
		ps[i] = new(T)
		*ps[i] = v
	}
}

func swap[T any](a, b *T) { *a, *b = *b, *a }

func main() {
	ar := [2]int{1, 2}
	fmt.Println(oneLine(ar), *ptr(ar), lines(ar), cmp(ar))
	qa, pa := ret(ar)
	fmt.Println(qa, *pa)
	var ba box[[2]int]
	fmt.Println(ba.set(ar), ba.v)
	psa := make([]*[2]int, 2)
	fill(psa, ar)
	fmt.Println(*psa[0], *psa[1])
	xa, ya := ar, [2]int{3, 4}
	swap(&xa, &ya)
	fmt.Println(xa, ya)
	fmt.Println(oneLine(5), *ptr(6), lines(7), cmp(8), plain(9))
	fmt.Println(oneLine("a"), *ptr("b"), lines("c"), cmp("d"))
	q, p := ret(3.5)
	fmt.Println(q, *p)
	var b box[string]
	fmt.Println(b.set("x"), b.v)
	ps := make([]*int, 2)
	fill(ps, 4)
	fmt.Println(*ps[0], *ps[1])
	x, y := 1, 2
	swap(&x, &y)
	fmt.Println(x, y)
}
