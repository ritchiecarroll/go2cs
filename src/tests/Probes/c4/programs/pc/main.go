package main

import "fmt"

func a[T any](v T, mut func(*T)) T {
	p := new(T)
	*p = v
	mut(&v)
	return *p
}
func b[T any](v T, mut func(*T)) T {
	p := new(T)
	*p = v
	mut(p)
	return v
}
func c[T any](v T, mut func(*T)) (T, T) {
	w := v
	p := new(T)
	*p = w
	q := new(T)
	*q = w
	mut(p)
	return *q, w
}
func d[T any](v T, mut func(*T)) T {
	var keep []*T
	for range 2 {
		p := new(T)
		*p = v
		mut(p)
		keep = append(keep, p)
	}
	return *keep[1]
}

func ptr[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func e[T any](v T, mut func(*T)) T {
	p := ptr(v)
	mut(p)
	return v
}

func main() {
	m := func(p *[2]int) { p[0] += 9 }
	x := [2]int{1, 2}
	fmt.Println(a(x, m), b(x, m), d(x, m), e(x, m))
	fmt.Println(c(x, m))
	n := func(p *int) { *p += 9 }
	fmt.Println(a(1, n), b(1, n), d(1, n), e(1, n))
}
