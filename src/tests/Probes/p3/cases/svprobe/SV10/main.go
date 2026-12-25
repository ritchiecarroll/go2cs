package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
	name string
}

func get(a *[25]uint64, i int) (v uint64, err any) {
	defer func() { err = recover() }()
	v = a[i]
	return
}

func put(a *[25]uint64, i int, x uint64) (err any) {
	defer func() { err = recover() }()
	a[i] = x
	return
}

func total(a *[25]uint64) (s uint64, err any) {
	defer func() { err = recover() }()
	for _, x := range a {
		s += x
	}
	return
}

func count(a *[25]uint64) int {
	n := 0
	for range a {
		n++
	}
	for i := range a {
		n += i
	}
	return n + len(a) + cap(a)
}

func slices(a *[25]uint64) {
	s := a[:]
	t := a[20:22:24]
	u := a[23:]
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
	t = append(t, 777)
	s[0] = 5
	u[1] = 6
	fmt.Println(a[0], a[22], a[24], t)
	w := (*a)[1:3]
	w[0] = 9
	fmt.Println(a[1], len(w), cap(w))
}

func inc(p *uint64) { *p++ }

func addrs(a *[25]uint64) {
	inc(&a[4])
	inc(&(*a)[4])
	p := &a[5]
	q := &a[5]
	*p = 11
	fmt.Println(a[4], *q, p == q, p == &a[6])
}

func byval(v [25]uint64) uint64 {
	v[0] = 1
	return v[0] + v[1]
}

func loads(a *[25]uint64, b *[25]uint64) {
	v := *a
	v[0] = 1000
	fmt.Println(a[0] == v[0], *a == *b, *a == v, byval(*a))
	*b = *a
	b[1]++
	fmt.Println(*a == *b, a[1], b[1])
	*a = *a
	fmt.Println(a[0], a[1], a[24])
	*a = [25]uint64{1: 3}
	fmt.Println(a[0], a[1], a[24])
}

func ops(a *[25]uint64) {
	a[0], a[1] = a[1], a[0]
	a[2]++
	a[3]--
	a[4] <<= 3
	a[5] ^= a[4]
	a[6] += a[5] * 2
	a[7] = a[7]<<1 | a[7]>>63
	i := 8
	a[i], a[i+1] = a[i+1]+1, a[i]+2
	fmt.Println(a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9])
}

func repoint(a *[25]uint64) uint64 {
	var tmp [25]uint64
	tmp[0] = 99
	a[0] = 1
	a = &tmp
	a[0]++
	return a[0]
}

func captured(a *[25]uint64) (r uint64) {
	defer func() { a[10] = 123; r += a[10] }()
	f := func(i int) { a[i] += 2 }
	f(10)
	f(11)
	return a[10] + a[11]
}

func rec(a *[25]uint64, n int) uint64 {
	if n == 0 {
		return a[12]
	}
	a[12] += uint64(n)
	return rec(a, n-1)
}

func both(a *[25]uint64, b *[25]uint64) {
	for i := range a {
		a[i] += b[i]
	}
outer:
	for i, x := range b {
		if i > 22 {
			break outer
		}
		if i%2 == 0 {
			continue
		}
		a[i] ^= x
		b[i+1] += 1
	}
}

func first(a *[25]uint64) *[25]uint64 { return a }

func show(tag string, a *[25]uint64) {
	var s uint64
	for i, x := range a {
		s = s*1099511628211 + x + uint64(i)
	}
	fmt.Println(tag, s)
}

func all(tag string, a *[25]uint64, b *[25]uint64, win bool) {
	for i := range a {
		a[i] = uint64(i) * 0x0101010101010101
		b[i] = uint64(i) + 7
	}
	show(tag, a)
	fmt.Println(get(a, 3))
	fmt.Println(get(a, 25))
	fmt.Println(get(a, -1))
	fmt.Println(put(a, 25, 1), put(a, 24, 5), a[24])
	fmt.Println(total(a))
	fmt.Println(count(a))
	if win {
		slices(a)
		addrs(a)
		show(tag, a)
	}
	loads(a, b)
	show(tag, b)
	ops(b)
	fmt.Println(repoint(b), b[0])
	fmt.Println(captured(b), b[10], b[11])
	fmt.Println(rec(b, 4), b[12])
	both(a, b)
	both(b, b)
	show(tag, a)
	show(tag, b)
	fmt.Println(first(a)[1], first(b) == b, first(a) == b, a != nil)
}

func main() {
	d := new(state)
	e := new(state)
	all("view", (*[25]uint64)(unsafe.Pointer(&d.a)), (*[25]uint64)(unsafe.Pointer(&e.a)), false)
	fmt.Println(d.a[0], d.a[8], d.a[9], d.a[199], e.a[0], e.a[9], e.a[96], d.n, e.n)
	var m, n [25]uint64
	all("plain", &m, &n, true)
	fmt.Println(m[0], m[1], m[24], n[0], n[1], n[12])
	fmt.Println(get(nil, 0))
	fmt.Println(put(nil, 0, 1))
	fmt.Println(total(nil))
	fmt.Println(count(nil))
}
