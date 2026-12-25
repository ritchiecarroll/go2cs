package main

import "unsafe"

type T struct{ a int }
type E interface{ M() }
type F func()
type M map[string]int

func main() {
	var p unsafe.Pointer
	var q *int
	var t *T
	var u uintptr
	var m map[string]int
	var m2 M
	var c chan int
	var r <-chan T
	var f func()
	var g F
	var e error
	var a any
	var s []int
	println(p)
	println(q, t)
	println(u)
	println(m, m2, c, r)
	println(f, g)
	println(e, a, E(nil))
	println(s)
	print(p, q, "\n")
	x := 5
	println(&x != nil, &T{} == nil)
	println(1.5, 2+3i, 'a', "s", true, int8(-3))
}

type Q chan int

func init() {
	var q Q
	println(q, Q(nil), make(Q) == nil)
	var e any = q
	println(e == nil)
	var pp **int
	println(pp, unsafe.Pointer(nil), []string(nil))
}
