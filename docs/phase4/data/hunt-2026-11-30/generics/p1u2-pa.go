package main

import "fmt"

type box[T any] struct{ t T }

func (b *box[T]) set(v T) { b.t = v }

func bindIndex[T ~[2]int](x any) {
	switch v := x.(type) {
	case T:
		v[0] = 9
		fmt.Println("bind index", v, x)
	}
}

func bindAddr[T ~[2]int](x any) {
	switch v := x.(type) {
	case T:
		p := &v
		(*p)[1] = 7
		f := func() { v[0]++ }
		f()
		fmt.Println("bind addr", v, *p, x)
	}
}

func bindAssign[T any](x any, next T) T {
	switch v := x.(type) {
	case T:
		p := &v
		old := v
		*p = next
		return old
	}
	return next
}

func plainBind(x any) {
	switch v := x.(type) {
	case [2]int:
		p := &v
		(*p)[1] = 7
		v[0] = 9
		fmt.Println("plain bind", v, x)
	}
}

func deferred[T any](b *box[T], v T) {
	defer b.set(v)
	g := b.set
	func() { g(v) }()
}

func loopCapture[T ~[2]int](start T) []func() T {
	var fs []func() T
	for a := start; a[0] < 2; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] = a[0] * 10
	}
	return fs
}

func main() {
	bindIndex[[2]int]([2]int{1, 2})
	bindAddr[[2]int]([2]int{1, 2})
	a, n := [2]int{1, 2}, [2]int{3, 4}
	old := bindAssign[[2]int](a, n)
	n[0] = 30
	old[1] = 20
	fmt.Println("bind assign", a, n, old)
	plainBind([2]int{1, 2})
	b := &box[[2]int]{}
	v := [2]int{5, 6}
	deferred(b, v)
	v[0] = 50
	fmt.Println("deferred", b.t, v)
	s := [2]int{0, 5}
	for _, f := range loopCapture(s) {
		fmt.Println("loop capture", f())
	}
	fmt.Println("loop start", s)
}
