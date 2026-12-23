package main

import "fmt"

// `p := new(T)` and `*p = x` on the next line are written as one box built from x. The box holds a copy of x, as the store
// writes one: a later change of x, or of what x was read from, does not reach *p, nor a change through p the other way.

type kept[T any] struct{ V T }

func (b *kept[T]) Ptr() *T { return &b.V }

type pair struct {
	N int
	A [2]int
}

func storeField[T any](v T, change func(*T)) T {
	b := &kept[T]{v}
	p := new(T)
	*p = b.V
	change(&b.V)
	return *p
}

func storeParam[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	change(p)
	return v, *p
}

func storeParamThenAddr[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	change(&v)
	return v, *p
}

func storeOnlyParam[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func storeTwice[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	*p = v
	q := new(T)
	*q = v
	change(p)
	return *p, *q
}

func storeMethod[T any](v T, change func(*T)) T {
	b := &kept[T]{v}
	p := new(T)
	*p = *b.Ptr()
	change(&b.V)
	return *p
}

func storeElem[T any](vs []T, change func(*T)) T {
	p := new(T)
	*p = vs[0]
	change(&vs[0])
	return *p
}

func storeDeref[T any](q *T, change func(*T)) (T, T) {
	p := new(T)
	*p = *q
	change(q)
	return *p, *q
}

func storeMapped[T any](m map[string]T, change func(*T)) (T, T) {
	p := new(T)
	*p = m["k"]
	change(p)
	return *p, m["k"]
}

func storeCalled[T any](f func() T, change func(*T)) T {
	p := new(T)
	*p = f()
	change(p)
	return *p
}

func storeApart[T any](v T, change func(*T)) (T, T) {
	p := new(T)
	fmt.Print("")
	*p = v
	change(p)
	return v, *p
}

func storeLocal[T any](v T, change func(*T)) (T, T) {
	w := v
	p := new(T)
	*p = w
	change(p)
	return w, *p
}

func storeBoxed[T any](v T, change func(*kept[T])) (kept[T], kept[T]) {
	b := kept[T]{v}
	p := new(kept[T])
	*p = b
	change(p)
	return b, *p
}

func storeAll[T any](name string, v func() T, change func(*T)) {
	fmt.Println(name, "field", storeField(v(), change))
	fmt.Print(name, " param ")
	fmt.Println(storeParam(v(), change))
	fmt.Print(name, " paramThenAddr ")
	fmt.Println(storeParamThenAddr(v(), change))
	fmt.Println(name, "onlyParam", *storeOnlyParam(v()))
	fmt.Print(name, " twice ")
	fmt.Println(storeTwice(v(), change))
	fmt.Println(name, "method", storeMethod(v(), change))
	fmt.Println(name, "elem", storeElem([]T{v()}, change))
	x := v()
	fmt.Print(name, " deref ")
	fmt.Println(storeDeref(&x, change))
	fmt.Print(name, " mapped ")
	fmt.Println(storeMapped(map[string]T{"k": v()}, change))
	fmt.Println(name, "called", storeCalled(v, change))
	fmt.Print(name, " apart ")
	fmt.Println(storeApart(v(), change))
	fmt.Print(name, " local ")
	fmt.Println(storeLocal(v(), change))
	fmt.Print(name, " boxed ")
	fmt.Println(storeBoxed(v(), func(b *kept[T]) { change(&b.V) }))
}

func stores() {
	storeAll("int", func() int { return 1 }, func(p *int) { *p = 9 })
	storeAll("array", func() [2]int { return [2]int{1, 2} }, func(p *[2]int) { p[0] = 9 })
	storeAll("nested", func() [2][2]int { return [2][2]int{{1, 2}, {3, 4}} }, func(p *[2][2]int) { p[1][0] = 9 })
	storeAll("struct", func() pair { return pair{1, [2]int{1, 2}} }, func(p *pair) { p.N, p.A[1] = 8, 9 })
	storeAll("slice", func() []int { return []int{1, 2} }, func(p *[]int) { (*p)[0] = 9 })
	storeAll("string", func() string { return "a" }, func(p *string) { *p += "b" })
}
