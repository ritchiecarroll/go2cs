// A type defined over another NAMED array: pointers into it, slices of it, and what shares its storage.
package main

import (
	"fmt"
	"unsafe"
)

type E [3]int
type E2 E
type M [2][3]int
type M2 M
type P[T any] [2]T
type P2 P[int]

type holder struct {
	F E2
	A [2]E2
	G M2
	Q P2
}

func bump(p *int) { *p += 100 }
func fill(s []int, v int) {
	for i := range s {
		s[i] = v
	}
}
func setp(p *E2) { p[1] = -1 }

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func main() {
	show("01 a pointer to an element, a pointer to the whole", func() string {
		x := E2{1, 2, 3}
		p := &x[1]
		*p = 20
		bump(&x[2])
		q := &x
		q[0] = 10
		(*q)[0]++
		setp(q)
		return fmt.Sprint(x, *p, " ", q == &x, p == &x[1], len(q), len(*q))
	})
	show("02 through a field", func() string {
		var h holder
		p := &h.F[1]
		*p = 5
		bump(&h.A[1][2])
		pa := &h.A[0]
		pa[0] = 7
		setp(&h.A[1])
		pg := &h.G[1]
		pg[2] = 9
		bump(&h.G[0][0])
		pq := &h.Q[1]
		*pq = 3
		ph := &h
		ph.F[0] = 1
		bump(&ph.A[0][1])
		return fmt.Sprint(h, " ", *p, *pa, *pg, *pq)
	})
	show("03 slices of it", func() string {
		x := E2{1, 2, 3}
		s := x[:]
		s[0] = 9
		t := x[1:]
		fill(t, 4)
		var h holder
		s2 := h.F[:2]
		s2 = append(s2, 8)
		s2 = append(s2, 99)
		s2[0] = 55
		m := M2{}
		r := m[1][:]
		fill(r, 6)
		n := copy(x[:], []int{7, 7})
		px := &x
		u := px[1:2]
		u[0] = -5
		return fmt.Sprint(x, len(s), cap(s), len(t), cap(t), " ", h.F, len(s2), s2[0], " ", m, n, " ", u, cap(u))
	})
	show("04 a copy is a copy", func() string {
		x := E2{1, 2, 3}
		y := x
		p := &y[0]
		*p = 50
		arr := [2]E2{x, x}
		pe := &arr[1]
		c := *pe
		c[0] = 1
		pe[0] = 2
		var h holder
		h.F = x
		h2 := h
		h2.F[0] = 70
		h2.A[1][1] = 71
		h2.G[1][1] = 72
		h2.Q[0] = 73
		var i any = x
		z := i.(E2)
		z[0] = 80
		m := map[string]E2{"k": x}
		w := m["k"]
		w[1] = 90
		return fmt.Sprint(x, y, " ", arr, c, " ", h, h2, " ", i, z, " ", m, w)
	})
	show("05 range", func() string {
		x := E2{1, 2, 3}
		sum := 0
		for i, v := range x {
			x[2] = 100
			sum += v * (i + 1)
		}
		y := E2{1, 2, 3}
		sum2 := 0
		for i, v := range &y {
			y[2] = 100
			sum2 += v * (i + 1)
		}
		z := E2{1, 2, 3}
		sum3 := 0
		for i, v := range z[:] {
			z[2] = 100
			sum3 += v * (i + 1)
		}
		m := M2{{1, 2, 3}, {4, 5, 6}}
		sum4 := 0
		for _, row := range m {
			m[1][0] = 1000
			row[1] = -1
			sum4 += row[0] + row[1]
		}
		n := 0
		for i := range x {
			n += i
		}
		return fmt.Sprint(sum, sum2, sum3, sum4, n, " ", x, y, z, m)
	})
	show("06 a generic one", func() string {
		q := P2{1, 2}
		pp := &q[1]
		*pp = 3
		r := q
		r[0] = 9
		s := q[:]
		s[0] = 4
		return fmt.Sprintf("%T %v %v %d %T", q, q, r, len(q), P[int](q))
	})
	show("07 sizes, and pointers of the types it is written over", func() string {
		x := E2{1, 2, 3}
		a := (*[3]int)(&x)
		a[0] = 11
		e := (*E)(&x)
		e[1] = 12
		b := (*E2)(a)
		b[2] = 13
		var m M2
		g := (*[2][3]int)(&m)
		g[1][2] = 14
		return fmt.Sprint(unsafe.Sizeof(x), unsafe.Sizeof(M2{}), unsafe.Sizeof(holder{}), unsafe.Sizeof(P2{}), " ", x, *a, *e, " ", m, " ", b == &x)
	})
	show("08 new, a literal's address, a map of pointers, a closure, a defer", func() string {
		n := new(E2)
		n[1] = 5
		l := &E2{1, 2, 3}
		l2 := l
		l2[0] = 6
		mp := map[string]*E2{"a": n}
		mp["a"][2] = 7
		x := E2{1, 2, 3}
		inc := func() { x[0]++ }
		inc()
		inc()
		func() {
			defer func() { x[1] = 22 }()
			x[2] = 33
		}()
		pp := &l
		(*pp)[1] = 8
		return fmt.Sprint(*n, *l, x, " ", l == l2, &x[0] == &x[0], &x[0] == &x[1])
	})
}
