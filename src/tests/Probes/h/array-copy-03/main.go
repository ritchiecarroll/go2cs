package main

import "fmt"

type arr [2]int

func (a *arr) bump()   { a[0]++ }
func (a arr) val() int { return a[0] }

type emb struct{ arr }
type ptrs struct {
	p *[2]int
	a [2]int
}

func copyOnly(b []int) (r [2]int)            { copy(r[:], b); return }
func appendOnly(b []int) (r [2]int, s []int) { r[0] = 4; s = append(b, r[:]...); return }
func rangeOnly() (r [2]int, n int) {
	r[1] = 3
	for _, v := range r[:] {
		n += v
	}
	return
}
func str() (r [2]byte, s string)         { r = [2]byte{65, 66}; s = string(r[:]); return }
func iife() (r [2]int)                   { func() { r[0] = 5 }(); return }
func valMethod() (r arr, f func() int)   { r[0] = 1; f = r.val; return }
func viaPtr(q *[2]int) (r ptrs, s []int) { r.p = q; s = r.p[:]; return }
func promoted() (r emb, f func())        { f = r.bump; return }
func spawned(done chan bool) (r [2]int, c chan int) {
	c = make(chan int, 1)
	go func() { <-done; r[0] = 7; c <- r[0] }()
	return
}
func deferredAddr() (r [2]int, s []int) { defer func() { s = r[:] }(); r[0] = 1; return }
func nestedLit() (r [2]int, f func() func() int) {
	f = func() func() int { return func() int { return r[0] } }
	return
}
func rangedDefer(t [2]int) (r [2]int, p *[2]int) {
	defer func() {}()
	for v := range func(y func([2]int) bool) { y(t) } {
		r = v
		p = &r
		return
	}
	return
}
func blank(t [2]int) (_ [2]int, r [2]int, p *[2]int) { r = t; p = &r; return }
func gslice[T ~[2]int](t T) (r T, s []int)           { r = t; s = r[:]; return }
func gelem[T ~[2]int](t T) (r T, e *int)             { r = t; e = &r[0]; return }

// explicit returns, the neighbours
func xslice[T ~[2]int](t T) (T, []int) { s := t[:]; return t, s }
func xelem[T ~[2]int](t T) (T, *int)   { e := &t[0]; return t, e }

type gbox[T any] struct{ v T }

func gstruct[T any](t T) (r gbox[T], p *gbox[T]) { r.v = t; p = &r; return }

func main() {
	t := [2]int{1, 2}
	fmt.Println(copyOnly([]int{1, 2}))
	fmt.Println(appendOnly(nil))
	fmt.Println(rangeOnly())
	fmt.Println(str())
	fmt.Println(iife())
	{
		r, f := valMethod()
		r[0] = 9
		fmt.Println("valMethod", r, f())
	}
	{
		q := t
		r, s := viaPtr(&q)
		s[0] = 9
		fmt.Println("viaPtr", *r.p, q)
	}
	{
		r, f := promoted()
		f()
		fmt.Println("promoted", r)
	}
	{
		d := make(chan bool)
		r, c := spawned(d)
		d <- true
		v := <-c
		fmt.Println("spawned", r, v)
	}
	{
		r, s := deferredAddr()
		s[0] = 9
		fmt.Println("deferredAddr", r, s)
	}
	{
		r, f := nestedLit()
		r[0] = 9
		fmt.Println("nestedLit", r, f()())
	}
	{
		r, p := rangedDefer(t)
		p[0] = 9
		fmt.Println("rangedDefer", r, *p)
	}
	{
		_, r, p := blank(t)
		p[0] = 9
		fmt.Println("blank", r, *p)
	}
	{
		r, s := gslice(t)
		s[0] = 9
		fmt.Println("gslice", r, s)
	}
	{
		r, e := gelem(t)
		*e = 9
		fmt.Println("gelem", r, *e)
	}
	{
		r, s := xslice(t)
		s[0] = 9
		fmt.Println("xslice", r, s)
	}
	{
		r, e := xelem(t)
		*e = 9
		fmt.Println("xelem", r, *e)
	}
	{
		r, p := gstruct(t)
		p.v[0] = 9
		fmt.Println("gstruct", r, *p)
	}
}
