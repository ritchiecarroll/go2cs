package main

import "fmt"

type Box[T any] struct{ V T }

func (b *Box[T]) Ptr() *T { return &b.V }

type S struct {
	N int
	A [2]int
}

func field[T any](v T, change func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	*p = b.V
	change(&b.V)
	return *p
}

func param[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	change(p)
	return v, *p
}

func paramThenAddr[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	change(&v)
	return v, *p
}

func onlyParam[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func twice[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	q := new(T)
	*q = v
	change(p)
	return *p, *q
}

func method[T any](v T, change func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	*p = *b.Ptr()
	change(&b.V)
	return *p
}

func elem[T any](vs []T, change func(*T)) T {
	p := new(T)
	*p = vs[0]
	change(&vs[0])
	return *p
}

func deref[T any](q *T, change func(*T)) (T, T) {
	p := new(T)
	*p = *q
	change(q)
	return *p, *q
}

func mapped[T any](m map[string]T, change func(*T)) (T, T) {
	p := new(T)
	*p = m["k"]
	change(p)
	return *p, m["k"]
}

func called[T any](f func() T, change func(*T)) T {
	p := new(T)
	*p = f()
	change(p)
	return *p
}

func apart[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	fmt.Print("")
	*p = v
	change(p)
	return v, *p
}

func local[T any](v T, change func(*T)) (T, T) {
	w := v
	p := new(T)
	*p = w
	change(p)
	return w, *p
}

func boxed[T any](v T, change func(*Box[T])) (Box[T], Box[T]) {
	b := Box[T]{v}
	p := new(Box[T])
	*p = b
	change(p)
	return b, *p
}

func all[T any](name string, v func() T, change func(*T)) {
	fmt.Println(name, "field", field(v(), change))
	fmt.Print(name, " param ")
	fmt.Println(param(v(), change))
	fmt.Print(name, " paramThenAddr ")
	fmt.Println(paramThenAddr(v(), change))
	fmt.Println(name, "onlyParam", *onlyParam(v()))
	fmt.Print(name, " twice ")
	fmt.Println(twice(v(), change))
	fmt.Println(name, "method", method(v(), change))
	fmt.Println(name, "elem", elem([]T{v()}, change))
	x := v()
	fmt.Print(name, " deref ")
	fmt.Println(deref(&x, change))
	fmt.Print(name, " mapped ")
	fmt.Println(mapped(map[string]T{"k": v()}, change))
	fmt.Println(name, "called", called(v, change))
	fmt.Print(name, " apart ")
	fmt.Println(apart(v(), change))
	fmt.Print(name, " local ")
	fmt.Println(local(v(), change))
	fmt.Print(name, " boxed ")
	fmt.Println(boxed(v(), func(b *Box[T]) { change(&b.V) }))
}

func main() {
	all("int", func() int { return 1 }, func(p *int) { *p = 9 })
	all("array", func() [2]int { return [2]int{1, 2} }, func(p *[2]int) { p[0] = 9 })
	all("nested", func() [2][2]int { return [2][2]int{{1, 2}, {3, 4}} }, func(p *[2][2]int) { p[1][0] = 9 })
	all("struct", func() S { return S{1, [2]int{1, 2}} }, func(p *S) { p.N, p.A[1] = 8, 9 })
	all("slice", func() []int { return []int{1, 2} }, func(p *[]int) { (*p)[0] = 9 })
	all("string", func() string { return "a" }, func(p *string) { *p += "b" })
}
