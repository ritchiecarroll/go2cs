package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unsafe"
)

type myErr struct{ c int }

func (e *myErr) Error() string { return fmt.Sprint("my", e.c) }

type valErr int

func (e valErr) Error() string { return fmt.Sprint("val", int(e)) }

type str string
type arr [3]int
type pt struct {
	a [2]int
	s []int
}
type num interface{ ~int | ~float64 }

func anyT() {
	var v any = 1
	get := func() any { return v }
	v, a := 5, get()
	fmt.Printf("%T %v %T %v\n", v, v, a, a)
	v, b := 'x', get()
	fmt.Printf("%T %v %T %v\n", v, v, b, b)
	v, c := 2.5, get()
	fmt.Printf("%T %v %T %v\n", v, v, c, c)
	v, d := str("q"), get()
	fmt.Printf("%T %v %T %v\n", v, v, d, d)
	v, e := "s", 1<<40
	_ = get()
	fmt.Printf("%T %v %T %v\n", v, v, e, e)
	v, f := [2]int{1, 2}, get()
	fmt.Printf("%T %v %T %v\n", v, v, f, f)
	v, g := (*int)(nil), get()
	fmt.Printf("%T %v %T %v %v\n", v, v, g, g, v == nil)
	v, h := func() int { return 3 }, get()
	fmt.Printf("%T %T %v\n", v, h, v.(func() int)())
	v, i := byte(7), get() == nil
	fmt.Printf("%T %v %v\n", v, v, i)
	v, j := []string{"z"}, get()
	fmt.Printf("%T %v %T %v\n", v, v, j, j)
	v, k := struct{ X int }{4}, get()
	fmt.Printf("%T %v %T %v\n", v, v, k, k)
}

func ifaces() {
	var err error
	msg := func() string {
		if err == nil {
			return "nil"
		}
		return err.Error()
	}
	err, a := &myErr{1}, msg()
	fmt.Println(err, a)
	err, b := valErr(2), msg()
	fmt.Println(err, b)
	e0 := &myErr{3}
	err, c := e0, msg()
	fmt.Println(err, c, err == e0)
	e0.c = 9
	fmt.Println(err)
	err, d := error(nil), msg()
	fmt.Println(err, d, err == nil)
	err, f := errors.Join(err, io.EOF), msg()
	fmt.Println(err, f)
	var np *myErr
	err, g := np, msg()
	fmt.Println(err == nil, g)
	var r io.Reader
	rd := func() int {
		if r == nil {
			return -1
		}
		b := make([]byte, 3)
		n, _ := r.Read(b)
		return n
	}
	r, n := strings.NewReader("abcde"), rd()
	fmt.Println(n, rd(), rd())
	var st fmt.Stringer
	sg := func() bool { return st == nil }
	st, o := &strings.Builder{}, sg()
	fmt.Printf("%T %v\n", st, o)
}

func consts() {
	x := 0
	next := func() int { x++; return x }
	x, a, b, c, d, e, f := next(), 'r', 1.0, "lit", uint8(200), 1<<40, 3+2i
	fmt.Printf("%d %T %T %T %T %T %T %v\n", x, a, b, c, d, e, f, f)
	x, g, h, i, j := next(), true, str("d"), "a"+"b", uintptr(3)
	next()
	fmt.Printf("%d %T %T %T %T\n", x, g, h, i, j)
	a++
	c += "z"
	i = i[1:]
	x, k, l, m := next(), float32(1), int8(-3), rune(65)
	l -= 126
	k /= 3
	fmt.Println(x, k, l, m, a, c, i, string(m))
	u := 1.0
	fl := func() float64 { u /= 3; return u }
	u, p, q := fl(), 1, fl()
	p <<= 40
	fmt.Println(u, p, q)
	u, t := 2, fl()
	u /= 4
	fmt.Println(u, t)
	var by byte = 1
	bf := func() byte { by <<= 1; return by }
	by, w, z := 255, bf(), "raw\xff"
	by++
	fmt.Println(by, w, len(z), z == "raw\xff")
	var i64 int64
	lf := func() int64 { return i64 }
	i64, y := 1<<62, lf()
	fmt.Println(i64, y)
	s := "s"
	sf := func() string { return s }
	s, s2 := `multi
line`, sf()
	fmt.Println(s, s2)
	s, s3 := "\xfe\x00", sf()
	fmt.Println(len(s), s3)
	ds := str("k")
	df := func() str { return ds }
	ds, d2 := "newk", df()
	fmt.Printf("%v %v %T\n", ds, d2, d2)
	ds, d3 := ds+"x"+d2, df()+"y"
	fmt.Println(ds, d3)
}

func copies() {
	a := arr{1, 2, 3}
	get := func() arr { a[0]++; return a }
	src := arr{7, 7, 7}
	a, b := src, get()
	src[0] = 0
	a[1] = 1
	fmt.Println(a, b, src)
	a, c := get(), a
	a[2] = 99
	fmt.Println(a, c)
	p := pt{[2]int{1, 2}, []int{3}}
	pg := func() pt { p.a[0]++; p.s[0]++; return p }
	p, q := pg(), pg()
	p.a[1] = 50
	fmt.Println(p, q)
	p, r := q, p
	p.a[0], r.a[1] = -1, -2
	fmt.Println(p, q, r)
	n := 1
	nf := func() int { return n }
	n, d, e := 2, src, nf()
	src[1] = 100
	d[2] = 5
	fmt.Println(n, d, e, src)
	n, w := 3, p
	w.a[0] = 77
	nf()
	fmt.Println(n, w, p)
	el := []arr{{1}, {2}}
	n, ea, _ := nf(), el[0], nf()
	el[0][0] = 9
	fmt.Println(n, ea, el)
}

func escapes() {
	n := 1
	bump := func(p *int) int { *p += 10; return *p }
	n, m := bump(&n), bump(&n)
	q := &m
	*q++
	fmt.Println(n, m)
	n, s, a := bump(&n), "abc", arr{n, 0, 0}
	ps, pa := &s, &a
	*ps += "d"
	pa[1] = 4
	fmt.Println(n, s, a)
	n, f := bump(&n), func() int { return n }
	fmt.Println(n, f())
	n, st := bump(&n), pt{}
	pst := &st
	pst.a[1] = 3
	fmt.Println(n, st)
	n, up := 5, unsafe.Pointer(&n)
	*(*int)(up) = 8
	fmt.Println(n)
	x := 3
	fx := func() int { return x }
	x, y, z := fx()+1, fx()+2, func() int { x++; return x }()
	g := func() { y++; z++ }
	g()
	fmt.Println(x, y, z)
	defer func() { fmt.Println("d", x, y) }()
	x, y2 := y, fx()
	y = x + y2
}

func gen[T num](v T, w T) (T, T) {
	f := func() T { v += w; return v }
	v, a := f(), f()
	v, b := 2, f()
	return a*b + v, b
}

func genAny[T any](v T, w []T) (T, []T, string) {
	f := func() string { return fmt.Sprintf("%v", v) }
	v, s := w[0], f()
	w, t := append(w, v), f()
	return v, w, s + t
}

func main() {
	anyT()
	ifaces()
	consts()
	copies()
	escapes()
	fmt.Println(gen(1, 2))
	fmt.Println(gen(1.5, 2))
	fmt.Println(genAny("a", []string{"b"}))
	fmt.Println(genAny(arr{1}, []arr{{2}}))
	for i := 0; i < 3; i++ {
		h := func() int { i++; return i }
		i, j := h(), h()
		fmt.Println(i, j)
	}
	for i, f := 0, (func() int)(nil); i < 2; i++ {
		f = func() int { return i }
		if i, k := 7, f(); k == 0 {
			i, l := 8, func() int { return i }()
			fmt.Println(i, k, l)
		}
	}
	sw := 1
	sf := func() int { return sw }
	switch sw, r := 4, sf(); {
	default:
		sw, t := 6, sw+r
		fmt.Println(sw, r, t)
	}
	ch := make(chan int, 4)
	ch <- 1
	ch <- 2
	ch <- 3
	c, ok := <-ch
	pc := &c
	c, d := 40, <-ch+*pc
	fmt.Println(c, d, ok)
}
