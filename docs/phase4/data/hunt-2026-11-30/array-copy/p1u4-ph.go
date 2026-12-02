package main

import "fmt"

type pair [2]int

type rec struct {
	n   int
	arr [2]int
}

// `var a T = start` with both a and start used afterwards.
func varBoth[T ~[2]int](start T) (T, T) {
	var a T = start
	a[1] += 10
	return a, start
}

// The same with a closure over a.
func varBothCaptured[T ~[2]int](start T) (T, T) {
	var a T = start
	f := func() T { return a }
	a[1] += 10
	return f(), start
}

// The short form, for contrast.
func shortBoth[T ~[2]int](start T) (T, T) {
	a := start
	a[1] += 10
	return a, start
}

// A var bound to another local of the type parameter.
func varLocal[T ~[2]int](start T) (T, T) {
	b := start
	var a T = b
	a[1] += 10
	b[0] += 5
	return a, b
}

// A var bound to an element and a field.
func varElem[T ~[2]int](xs []T, h struct{ arr T }) (T, T) {
	var a T = xs[0]
	var c T = h.arr
	a[1] += 10
	c[1] += 20
	return a, c
}

// Two vars in one declaration, and a var with no type.
func varTwo[T ~[2]int](start T) (T, T, T) {
	var a, b T = start, start
	var c = start
	a[1] += 10
	b[1] += 20
	c[1] += 30
	return a, b, c
}

// Any type parameter, instantiated with a struct that holds an array.
func varAny[T any](start T, set func(*T)) (T, T) {
	var a T = start
	set(&a)
	return a, start
}

// The plain array twin.
func plainVar(start [2]int) ([2]int, [2]int) {
	var a [2]int = start
	a[1] += 10
	return a, start
}

func main() {
	p := pair{0, 1}
	q := [2]int{0, 1}
	fmt.Println(varBoth(p))
	fmt.Println(varBoth(q))
	fmt.Println(varBothCaptured(p))
	fmt.Println(varBothCaptured(q))
	fmt.Println(shortBoth(p))
	fmt.Println(shortBoth(q))
	fmt.Println(varLocal(p))
	fmt.Println(varLocal(q))
	xs := []pair{{0, 1}}
	fmt.Println(varElem(xs, struct{ arr pair }{p}))
	fmt.Println(xs, p)
	fmt.Println(varTwo(p))
	fmt.Println(varTwo(q))
	r := rec{1, [2]int{0, 1}}
	fmt.Println(varAny(r, func(x *rec) { x.arr[1] += 10 }))
	fmt.Println(varAny(q, func(x *[2]int) { x[1] += 10 }))
	fmt.Println(plainVar(q))
	fmt.Println(p, q, r)
}
