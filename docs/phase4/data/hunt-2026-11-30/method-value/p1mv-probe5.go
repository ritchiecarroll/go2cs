package main

import "fmt"

type N int

func (n N) Get() int { return int(n) }

type C struct{ n int }

func (c C) Get() int      { return c.n }
func (c C) Add(d int) int { return c.n + d }
func (c *C) Inc() int     { c.n++; return c.n }

type Mid struct{ *C }
type Outer struct{ Mid }
type M2 struct{ C }
type O2 struct{ *M2 }
type W struct{ *C }

type buf []int

func (b buf) bump() int { b[0]++; return b[0] }

type T struct {
	xs []int
	k  int
}

func (t T) bump() int { t.xs[0]++; return t.xs[0] + t.k }

type A [2]int

func (a A) sum() int { a[0]++; return a[0] + a[1] }

var calls int

func mkw() W { calls++; return W{&C{calls}} }

func main() {
	o := Outer{Mid{&C{1}}}
	fo := o.Get
	o.n = 9
	o2 := O2{&M2{C{1}}}
	fo2 := o2.Get
	fadd := o2.Add
	o2.n = 9
	ws := []W{{&C{1}}}
	fws := ws[0].Get
	ws[0].n = 9
	fmk := mkw().Get
	fmt.Println(fo(), fo2(), fadd(1), fws(), fmk()+fmk(), calls)

	finc := (&C{n: 1}).Inc
	finc()
	fb := buf{1}.bump
	fb()
	ft := T{xs: []int{1}, k: 1}.bump
	ft()
	fa := A{1, 2}.sum
	fa()
	fk := N(5).Get
	fc := C{n: 4}.Get
	fmt.Println(finc(), fb(), ft(), fa(), fk(), fc())

	func() {
		defer func() { fmt.Println("recovered:", recover() != nil) }()
		var w W
		f := w.Get
		fmt.Println("bound")
		_ = f
	}()

	x := C{1}
	px := &x
	fi := px.Inc
	x.n = 10
	fmt.Println(fi(), x.n)
	pp := &px
	fpp := (*pp).Get
	fpi := (*pp).Inc
	y := C{50}
	px = &y
	fmt.Println(fpp(), fpi(), y.n)
}
