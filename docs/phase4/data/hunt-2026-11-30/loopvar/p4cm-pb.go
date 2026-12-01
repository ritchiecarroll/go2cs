package main

import "fmt"

type Inner struct{ n int }

func (i *Inner) Inc() { i.n++ }

type Mid struct{ in Inner }

type T struct {
	n   int
	mid Mid
	in  Inner
	arr [2]Inner
}

func (t *T) Inc() { t.n++ }

func a0() {
	t := T{}
	f := func() int { return t.n }
	(t).Inc()
	fmt.Println("a0", f(), t.n)
}

func b0() {
	t := T{}
	f := func() int { return t.mid.in.n }
	t.mid.in.Inc()
	fmt.Println("b0", f(), t.mid.in.n)
}

func c0() {
	t := T{}
	f := func() int { return t.in.n }
	t.in.Inc()
	fmt.Println("c0", f(), t.in.n)
}

func d0() {
	t := T{}
	f := func() int { return t.arr[1].n }
	t.arr[1].Inc()
	fmt.Println("d0", f(), t.arr[1].n)
}

func e0() {
	t := T{}
	f := func() int { return t.n }
	t.Inc()
	fmt.Println("e0", f(), t.n)
}

func g0() {
	arr := [2]Inner{}
	f := func() int { return arr[0].n }
	arr[0].Inc()
	fmt.Println("g0", f(), arr[0].n)
}

// b1: the deep chain as a goroutine-style deferred reader
func b1() {
	t := T{}
	defer func() { fmt.Println("b1", t.mid.in.n) }()
	t.mid.in.Inc()
	t.mid.in.Inc()
}

// g1: a per-iteration array clause variable, plain element write
func g1() {
	var fs []func() int
	for arr := [2]int{}; arr[0] < 3; {
		fs = append(fs, func() int { return arr[0] })
		arr[0]++
	}
	fmt.Println("g1", len(fs), fs[0](), fs[1](), fs[2]())
}

// g2: a per-iteration struct clause variable holding an array
func g2() {
	var fs []func() int
	for t := (T{}); t.arr[0].n < 3; {
		fs = append(fs, func() int { return t.arr[0].n })
		t.arr[0].n++
	}
	fmt.Println("g2", len(fs), fs[0](), fs[1](), fs[2]())
}

func main() {
	a0()
	b0()
	c0()
	d0()
	e0()
	g0()
	b1()
	g1()
	g2()
}
