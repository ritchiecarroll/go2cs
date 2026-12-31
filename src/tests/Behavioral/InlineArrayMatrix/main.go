// A struct laid over bytes that holds an array of arrays. Each use of the whole array, of a row and of an element reads and writes the
// struct's own bytes, or takes a copy, as in Go. A whole use kept the struct out of Go's layout, and the read of an element then
// took the matrix for a .NET reference: with small integers the process ended.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type mesh struct {
	M [3][4]int32
	N int32
}

func over() ([]byte, *mesh) {
	b := make([]byte, unsafe.Sizeof(mesh{}))
	f := unsafe.Slice((*int32)(unsafe.Pointer(&b[0])), 13)
	for i := range f {
		f[i] = int32(i) + 1
	}
	return b, (*mesh)(unsafe.Pointer(&b[0]))
}

func trace(m [3][4]int32) int32   { m[0][0]++; return m[0][0] + m[1][1] + m[2][2] }
func (h *mesh) get() [3][4]int32  { return h.M }
func (h *mesh) set(m [3][4]int32) { h.M = m }
func both() ([3][4]int32, [4]int32, error) {
	return [3][4]int32{1: {1, 1, 1, 1}}, [4]int32{8, 8}, nil
}
func rows(rs ...[4]int32) (n int32) {
	for _, r := range rs {
		n += r[3]
	}
	return
}
func bump(r *[4]int32) { r[0] += 100 }

type vec [2]int16

func (v vec) dot(o vec) int { return int(v[0])*int(o[0]) + int(v[1])*int(o[1]) }
func (v *vec) neg()         { v[0], v[1] = -v[0], -v[1] }

type mat [2]vec

func (m mat) String() string  { return fmt.Sprint("|", m[0], m[1], "|") }
func (m mat) two() (mat, vec) { return m.t(), m[1] }
func (m mat) t() mat          { return mat{{m[0][0], m[1][0]}, {m[0][1], m[1][1]}} }

type cell struct {
	id uint8
	v  vec
}

func (c *cell) hit() int { c.id++; c.v.neg(); return int(c.id) }

type block struct {
	A    mat
	Cube [2][2][2]uint8
	Cs   [2][2]cell
	Tail uint16
}

func whole() {
	b, h := over()
	fmt.Println(h.N, h.M[2][1], len(h.M), len(h.M[0]), h.M)
	m := h.M
	m[0][0] = 99
	fmt.Println(m, h.M[0][0], h.M == m, m != h.M, h.M == [3][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}})
	fmt.Println(trace(h.M), h.get()[2], rows(h.M[0], h.M[2], m[1]), h.M[0][0])
	h.set(m)
	h.M[1] = [4]int32{1: 7}
	h.M[2], h.M[0] = h.M[0], h.M[2]
	fmt.Println(b)
	m, h.M = h.M, m
	fmt.Println(m, h.M)
	g := *h
	g.M[1][1] = -1
	fmt.Println(g, h.M[1], g == *h, mesh{M: m, N: 5}, mesh{M: [3][4]int32{2: m[0]}})
	keys := map[[3][4]int32]string{h.M: "h", m: "m"}
	fmt.Println(keys[h.M], keys[g.M] == "", len(keys))
	var x any = h.M
	_, ok := x.([3][4]int32)
	fmt.Println(ok, x == any(h.M), reflect.TypeOf(h.M), reflect.ValueOf(*h).Field(0).Index(2).Index(3).Int())
	i, err := 1, error(nil)
	h.M, m[i], err = both()
	fmt.Println(h.M, m[1], err)
	m, h.M[i], err = both()
	fmt.Println(h.M, m)
	h.M = [3][4]int32{}
	fmt.Println(b[:52], h.N)
}

func row() {
	b, h := over()
	r := h.M[1]
	r[0] = 50
	p := &h.M[1]
	p[2] = 70
	q := &h.M[1][3]
	*q++
	bump(p)
	bump(&h.M[2])
	fmt.Println(r, h.M, *p, p == &h.M[1])
	s := h.M[0][1:]
	s[0] = -1
	copy(h.M[2][2:], s)
	fmt.Println(s, h.M, len(s), cap(s), b[4:8])
	*p = r
	for i, r := range h.M {
		r[0] = 0
		for j, x := range r {
			h.M[i][j] = x * 2
		}
	}
	for i := range h.M {
		h.M[i][i]--
	}
	fmt.Println(h.M)
	switch h.M[0] {
	case [4]int32{}:
		fmt.Println("zero")
	case h.M[0]:
		fmt.Println("same")
	}
}

func named() {
	b := make([]byte, unsafe.Sizeof(block{}))
	for i := range b {
		b[i] = byte(i % 5)
	}
	h := (*block)(unsafe.Pointer(&b[0]))
	fmt.Println(h.A, h.A.t(), h.A[1].dot(h.A[0]), h.Cube, h.Cube[1], h.Cube[1][0][1], h.Tail)
	h.A[1].neg()
	h.A, h.Cs[0][0].v = h.A.two()
	a := h.A.t()
	h.A = a.t()
	h.Cube[0] = h.Cube[1]
	c := h.Cube
	c[0][0][0] = 200
	h.Cube[1][1] = c[0][0]
	fmt.Println(h.A, a, c, h.Cube, h.A == a.t())
	fmt.Println(h.Cs[1][0].hit(), h.Cs[1][0].hit(), h.Cs[1][0], h.Cs[0][1].v.dot(vec{1, 2}))
	h.Cs[0][1].v.neg()
	pc := &h.Cs[0][1]
	pc.v[0] = 9
	pv := &h.Cs[0][1].v
	pv.neg()
	fmt.Println(h.Cs, *pc, len(h.Cs[0]))
	k := *h
	k.Cs[1][1].id = 77
	k.A[0][0] = 5
	fmt.Println(k, k == *h, h.Cs[1][1].id)
}

func main() {
	whole()
	row()
	named()
}
