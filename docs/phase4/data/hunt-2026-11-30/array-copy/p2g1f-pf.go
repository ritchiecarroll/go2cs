package main

import "fmt"

type A3 [3]int

func (a A3) Put(out *string) { *out = fmt.Sprint([3]int(a)) }

type putter interface{ Put(out *string) }

func show[T ~[3]int](a T, out *string) { *out = fmt.Sprint(a) }

func showWait[T ~[3]int](a T, out *string, start, done chan bool) {
	<-start
	*out = fmt.Sprint(a)
	done <- true
}

func putWait[T putter](a T, out *string, start, done chan bool) {
	<-start
	a.Put(out)
	done <- true
}

// A deferred call takes its argument when the defer statement runs.
func deferArg[T ~[3]int](a T, w func(), out *string) {
	defer show(a, out)
	w()
}

// The same through a closure that is deferred: the closure reads the function's own copy at return.
func deferClosure[T putter](a T, w func(), out *string) {
	defer func() { a.Put(out) }()
	w()
}

// A method value binds its receiver when it is made.
func methodValue[T putter](a T, w func(), out *string) {
	f := a.Put
	w()
	f(out)
}

// A go statement takes its argument when it runs; the goroutine reads it later.
func goArg[T ~[3]int](a T, w func(), out *string) {
	start, done := make(chan bool), make(chan bool)
	go showWait(a, out, start, done)
	w()
	close(start)
	<-done
}

func goRecv[T putter](a T, w func(), out *string) {
	start, done := make(chan bool), make(chan bool)
	go putWait(a, out, start, done)
	w()
	close(start)
	<-done
}

// A plain call after the write, for contrast: the callee's parameter is its own copy.
func plainAfter[T ~[3]int](a T, w func(), out *string) {
	w()
	show(a, out)
}

// A closure made before the write and called after it.
func closureAfter[T ~[3]int](a T, w func(), out *string) {
	f := func() { show(a, out) }
	w()
	f()
}

// A deferred call whose argument is an element and a field path of the value.
func deferElem[T ~[3]int](a T, w func(), out *string) {
	defer func(v int) { *out = fmt.Sprint(v) }(a[0])
	w()
}

func main() {
	var o [8]string
	a1 := A3{1, 2, 3}
	deferArg(a1, func() { a1[0] = 91 }, &o[0])
	a2 := A3{1, 2, 3}
	deferClosure(a2, func() { a2[0] = 92 }, &o[1])
	a3 := A3{1, 2, 3}
	methodValue(a3, func() { a3[0] = 93 }, &o[2])
	a4 := A3{1, 2, 3}
	goArg(a4, func() { a4[0] = 94 }, &o[3])
	a5 := A3{1, 2, 3}
	goRecv(a5, func() { a5[0] = 95 }, &o[4])
	a6 := A3{1, 2, 3}
	plainAfter(a6, func() { a6[0] = 96 }, &o[5])
	a7 := A3{1, 2, 3}
	closureAfter(a7, func() { a7[0] = 97 }, &o[6])
	a8 := A3{1, 2, 3}
	deferElem(a8, func() { a8[0] = 98 }, &o[7])
	fmt.Println(o)
	fmt.Println(a1, a2, a3, a4, a5, a6, a7, a8)
}
