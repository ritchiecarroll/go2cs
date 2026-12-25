package main

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

type T struct {
	n int
	a [2]int
}
type myErr struct{ s string }

func (e *myErr) Error() string { return e.s }

type name string
type op func(int) int

type I interface{ M() int }

func (t T) M() int { return t.n }

func (t *T) inc() int { t.n++; return t.n }

func gen[E any](e E, f func() E) (E, E) {
	x := e
	g := func() E { _ = x; return f() }
	x, y := f(), g()
	return x, y
}

func named() (res string, err error) {
	defer func() { recover(); res += "!" }()
	get := func() string { return "[" + res + "]" }
	res = "a"
	res, more := "b", get()
	return res + more, nil
}

func main() {
	// int family
	x := 1
	fx := func() int { x += 3; return x }
	x, y := fx(), fx()
	fmt.Println(x, y)
	x, p := 10, &y
	*p = fx()
	fmt.Println(x, y)
	x, yy := fx(), fx()
	yp := &yy
	*yp += 100
	fmt.Println(x, yy)

	// narrow and unsigned
	var b byte = 3
	fb := func() byte { b *= 100; return b }
	b, c := 75, fb()
	fmt.Println(b, c)
	b, d := b+200, fb()
	fmt.Println(b, d)
	var u64 uint64 = 1
	fu := func() uint64 { u64 <<= 3; return u64 }
	u64, u2, ok := 1<<63, fu(), u64 > 0
	fmt.Println(u64, u2, ok)
	var f32 float32 = 1
	ff := func() float32 { f32 /= 3; return f32 }
	f32, g32, half := 1, ff(), 0.5
	fmt.Println(f32, g32, half)
	r := 'a'
	fr := func() rune { r++; return r }
	r, r2 := 'z', fr()
	fmt.Println(r, r2, string(r))

	// strings
	s := "one"
	fs := func() string { s = s + "."; return s }
	s, s2, s3 := "", fs(), "lit"
	fmt.Println(s, s2, s3)
	s, s4 := s2+"x", fs()
	fmt.Println(s, s4)
	n := name("n")
	fn := func() name { n += "+"; return n }
	n, n2 := "fixed", fn()
	fmt.Println(n, n2)
	n, n3 := "", name("q")+fn()
	fmt.Println(n, n3)
	s, bs, k := "abc", []byte(fs()), len(fs())
	fmt.Println(s, string(bs), k)

	// interfaces
	var err error = errors.New("start")
	fe := func() string { return err.Error() }
	err, was := &myErr{"mine"}, fe()
	fmt.Println(err, was)
	err, now := nil, fe()
	fmt.Println(err, now)
	var a any = 1
	fa := func() any { return a }
	a, a2 := "text", fa()
	fmt.Println(a, a2)
	a, a3, a4 := 7, fa(), any(nil)
	fmt.Println(a, a3, a4)
	var i I = T{n: 4}
	fi := func() int { return i.M() }
	i, i2 := T{n: 5}, fi()
	fmt.Println(i.M(), i2)
	i, i3 := &T{n: 6}, I(T{n: fi()})
	fmt.Println(i.M(), i3.M())

	// structs and arrays are copied
	t := T{n: 1}
	ft := func() T { t.n++; t.a[0] = t.n; return t }
	t, t2 := ft(), t
	t2.a[1] = 9
	fmt.Println(t, t2)
	t, t3 := T{}, t.inc()
	fmt.Println(t, t3)
	arr := [3]int{1, 2, 3}
	fr3 := func() int { arr[0] = 50; return arr[0] }
	arr, first := [3]int{7, 8, 9}, fr3()
	arr2, arr := arr, [3]int{first, first, first}
	arr2[0] = 1
	fmt.Println(arr, arr2, first)

	// functions, maps, pointers, slices, channels
	h := func(n int) int { return n }
	fh := func() int { return h(5) }
	h, h2 := func(n int) int { return n * 2 }, fh()
	fmt.Println(h(5), h2)
	mm := map[string]int{"k": 1}
	fm := func() int { return mm["k"] }
	mm, m2 := map[string]int{"k": 2}, fm()
	fmt.Println(mm, m2)
	mm, m3 := nil, fm()
	fmt.Println(mm == nil, m3)
	xs := []int{1, 2, 3}
	fxs := func() int { return len(xs) }
	xs, l := xs[1:], fxs()
	fmt.Println(xs, l)
	xs, l2, l3 := append(xs, 4), fxs(), xs
	fmt.Println(xs, l2, l3)
	var ptr *int
	fp := func() bool { return ptr == nil }
	ptr, isNil := &x, fp()
	fmt.Println(*ptr == x, isNil)
	up := unsafe.Pointer(&x)
	fup := func() bool { return up == nil }
	up, uok, up2 := nil, fup(), unsafe.Pointer(ptr)
	fmt.Println(up == nil, uok, up2 != nil)
	x, met := 1, T{n: 9}.M
	x, met2 := fx(), (&T{n: 3}).inc
	fmt.Println(x, met(), met2())
	x, lit, named1 := fx(), func(q int) int { return q + x }, op(func(q int) int { return -q })
	fmt.Println(x, lit(1), named1(4))
	x, anon := fx(), struct{ A, B int }{fx(), 2}
	fmt.Println(x, anon)
	fmt.Println(gen("e", func() string { return "f" }))
	fmt.Println(gen(1, func() int { return 2 }))
	fmt.Println(named())

	// shadowing and loops
	for i := 0; i < 3; i++ {
		q := i
		fq := func() int { q += 10; return q }
		q, z := fq(), fq()
		if q, z := z, q; q > z {
			q, zz := fq(), z
			fmt.Println("in", q, zz)
		}
		fmt.Println("out", i, q, z)
	}
	// a panic, not a call, in the later value
	func() {
		kept := 1
		defer func() { recover(); fmt.Println("kept", kept) }()
		none := []int{}
		kept, late := 2, none[len(none)]
		_, _ = late, strings.ToUpper("")
	}()
}
