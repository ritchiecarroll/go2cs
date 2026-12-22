// Guards the length of a pointer to an array converted, through unsafe.Pointer, from a pointer to a longer array of the
// same elements: `(*[16]byte)(unsafe.Pointer(&k))` with k a [32]byte. Go's result is 16 long everywhere, and is k's own
// address: a store through it leaves k's other 16 bytes alone, two such pointers are equal and one map key, and
// converting back gives &k. array<E> is one C# type for every length, so the conversion used to answer k's own pointer,
// 32 long, for a value, a slice, a range, a copy and a store. Elements that hold references ([2]string over a
// [3]string), defined array types and arrays of arrays take the same rule. What no pointer can answer here, inner
// arrays of another length, is refused by name, in GolibTests/ArrayPointerLengthTests.
package main

import (
	"fmt"
	"unsafe"
)

type up = unsafe.Pointer

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if len(s) > 90 {
				s = s[:90]
			}
			fmt.Println(n, "PANIC", s)
		}
	}()
	f()
}

type H [32]byte
type G [16]byte
type S struct {
	N int
	A [32]byte
	P *int
}
type F struct {
	A [32]byte
	Z string
}
type R struct {
	s string
	n int
}

func (g *G) sum() (s int) {
	for _, x := range g {
		s += int(x)
	}
	return
}
func fill() (k [32]byte) {
	for i := range k {
		k[i] = byte(i)
	}
	return
}
func ln(p *[16]byte) int  { return len(p[:]) + len(*p) }
func conv(p up) *[16]byte { return (*[16]byte)(p) }

var glob = fill()

func main() {
	k := fill()
	try("alias", func() {
		v := (*[16]byte)(up(&k))
		v[3] = 77
		k[4] = 88
		fmt.Println("alias", k[3], v[4], len(v[:]), cap(v[:]))
	})
	try("whole", func() { v := (*[16]byte)(up(&k)); k = fill(); v[0] = 9; fmt.Println("whole", k[0], v[5]) })
	try("store", func() { v := (*[16]byte)(up(&k)); *v = [16]byte{1, 2}; fmt.Println("store", k) })
	try("oob", func() { v := (*[16]byte)(up(&k)); i := 16; v[i] = 1; fmt.Println("oob", k[16]) })
	try("var", func() { p := up(&k); v := (*[16]byte)(p); fmt.Println("var", len(*v), ln(v), ln(conv(p))) })
	try("uptr", func() { p := up(uintptr(up(&k))); v := (*[16]byte)(p); fmt.Println("uptr", len(v[:]), len(*v)) })
	try("add", func() { v := (*[16]byte)(unsafe.Add(up(&k), 8)); fmt.Println("add", len(v[:]), v[0]) })
	try("glob", func() {
		v := (*[16]byte)(up(&glob))
		v[1] = 5
		fmt.Println("glob", len(*v), glob[1], *v == [16]byte(glob[:16]))
	})
	try("field", func() {
		s := &S{A: fill()}
		v := (*[16]byte)(up(&s.A))
		v[2] = 200
		fmt.Println("field", len(v[:]), len(*v), s.A[2])
	})
	try("ptr", func() { q := &k; v := (*[16]byte)(up(q)); fmt.Println("ptr", len(v[:]), len(*v)) })
	try("first", func() { s := &F{A: fill()}; v := (*[16]byte)(up(s)); fmt.Println("first", len(v[:]), v[7]) })
	try("defsrc", func() {
		h := H(fill())
		v := (*[16]byte)(up(&h))
		v[0] = 3
		fmt.Println("defsrc", len(v[:]), len(*v), h[0])
	})
	try("defdst", func() {
		v := (*G)(up(&k))
		fmt.Println("defdst", len(v[:]), len(*v), v.sum())
		v[1] = 60
		fmt.Println("defdst", k[1])
	})
	try("defboth", func() {
		h := H(fill())
		v := (*G)(up(&h))
		fmt.Println("defboth", len(v[:]), len(*v), v.sum())
		v[1] = 60
		fmt.Println("defboth", h[1])
	})
	try("defval", func() { g := *(*G)(up(&k)); fmt.Println("defval", len(g), g) })
	try("typed", func() {
		h := H(fill())
		v := (*[32]byte)(&h)
		w := (*[8]byte)(up(v))
		fmt.Println("typed", len(*w), len(w[:]))
	})
	try("again", func() {
		v := (*[16]byte)(up(&k))
		w := (*[4]byte)(up(v))
		x := (*[32]byte)(up(v))
		fmt.Println("again", len(*w), len(w[:]), len(*x), x[20])
	})
	try("same", func() { v := (*[32]byte)(up(&k)); fmt.Println("same", v == &k, len(*v)) })
	try("eq", func() {
		v := (*[16]byte)(up(&k))
		w := (*[16]byte)(up(&k))
		fmt.Println("eq", v == w, up(v) == up(&k), uintptr(up(v)) == uintptr(up(&k)), &v[1] == &k[1])
	})
	try("strs", func() {
		a := [3]string{"a", "b", "c"}
		v := (*[2]string)(up(&a))
		c := *v
		v[1] = "z"
		fmt.Println("strs", len(c), c, a, len(v[:]))
	})
	try("strrange", func() {
		a := [3]string{"a", "b", "c"}
		v := (*[2]string)(up(&a))
		for i, s := range v {
			fmt.Print(i, s, " ")
		}
		fmt.Println()
	})
	try("strval", func() { a := [3]string{"a", "b", "c"}; c := *(*[2]string)(up(&a)); fmt.Println("strval", len(c), c) })
	try("strassign", func() {
		a := [3]string{"a", "b", "c"}
		*(*[2]string)(up(&a)) = [2]string{"x", "y"}
		fmt.Println("strassign", a)
	})
	try("strslice", func() {
		a := [3]string{"a", "b", "c"}
		s := (*[2]string)(up(&a))[:]
		fmt.Println("strslice", len(s), cap(s), s)
	})
	try("stridx", func() { a := [3]string{"a", "b", "c"}; i := 2; fmt.Println("stridx", (*[2]string)(up(&a))[i]) })
	try("strelem", func() {
		a := [3]string{"a", "b", "c"}
		v := (*[2]string)(up(&a[1]))
		fmt.Println("strelem", len(*v), v[0])
	})
	try("ptrs", func() {
		x, y := 1, 2
		a := [4]*int{&x, &y}
		v := (*[2]*int)(up(&a))
		fmt.Println("ptrs", len(*v), *v[1], v[1] == &y)
	})
	try("structs", func() {
		a := [3]R{{"a", 1}, {"b", 2}, {"c", 3}}
		v := (*[2]R)(up(&a))
		v[0].n = 5
		fmt.Println("structs", len(*v), *v, a[0])
	})
	try("ifaces", func() { a := [3]any{1, "b", nil}; v := (*[2]any)(up(&a)); fmt.Println("ifaces", len(*v), *v) })
	try("nils", func() {
		var a *[3]string
		v := (*[2]string)(up(a))
		fmt.Println("nils", v == nil, len(v))
		n := 0
		for range v {
			n++
		}
		fmt.Println("nils", n)
	})
	try("nilb", func() { var a *[32]byte; v := (*[16]byte)(up(a)); fmt.Println("nilb", v == nil, len(v)) })
	try("anyT", func() {
		v := (*[16]byte)(up(&k))
		var i any = v
		_, ok := i.(*[16]byte)
		_, whole := i.(*[32]byte)
		fmt.Printf("anyT %T %v %v\n", i, ok, whole)
	})
	try("anyV", func() { v := (*[2]string)(up(&[3]string{"q", "r", "s"})); fmt.Printf("anyV %T %v %T\n", v, *v, *v) })
	try("zero", func() { v := (*[0]byte)(up(&k)); fmt.Println("zero", len(*v), len(v[:]), v != nil) })
	try("zerostore", func() {
		var q [32]byte
		v := (*[16]byte)(up(&q))
		v[15] = 4
		w := (*[16]byte)(up(&q[16]))
		w[0] = 6
		fmt.Println("zerostore", q)
	})
	try("chain", func() {
		a, b := (*[16]byte)(up(&k)), (*[16]byte)(up(&k[16]))
		*a, *b = *b, *a
		fmt.Println("chain", k[0], k[16])
	})
	try("ret", func() {
		f := func() *[8]byte { t := fill(); return (*[8]byte)(up(&t)) }
		r := f()
		fmt.Println("ret", *r, len(r[:]))
	})
	try("copy", func() { v := (*[16]byte)(up(&k)); fmt.Println("copy", copy(v[:], fill2())) })
	try("map", func() {
		m := map[[16]byte]int{*(*[16]byte)(up(&k)): 1}
		fmt.Println("map", m[*(*[16]byte)(up(&k))], len(m))
	})
	definedAndBack()
	arrays()
	try("bool", func() { a := [4]bool{true}; v := (*[2]bool)(up(&a)); fmt.Println("bool", *v, len(*v)) })
}
func fill2() []byte { return make([]byte, 40) }

type Q [2][4]byte

func definedAndBack() {
	k := fill()
	try("g1", func() {
		p := up(&k)
		v := (*G)(p)
		v[2] = 99
		fmt.Println("g1", k[2], len(v), v == (*G)(up(&k)), up(v) == p)
	})
	try("g2", func() { v := (*G)(up(&k)); *v = G{1}; fmt.Println("g2", k) })
	try("g3", func() { v := (*G)(up(&k)); w := (*[32]byte)(up(v)); fmt.Println("g3", w == &k, len(*w)) })
	try("g4", func() {
		v := (*[16]byte)(up(&k))
		w := (*[32]byte)(up(v))
		m := map[*[16]byte]int{v: 1}
		fmt.Println("g4", w == &k, m[(*[16]byte)(up(&k))])
	})
	try("g5", func() {
		h := H(fill())
		v := (*[16]byte)(up(&h))
		w := (*H)(up(v))
		fmt.Println("g5", w == &h, len(*w), w[31])
	})
	try("g6", func() {
		z := [3][4]byte{{1}, {2}, {3}}
		v := (*Q)(up(&z))
		v[1][1] = 9
		fmt.Println("g6", len(v), *v, z)
	})
	try("g7", func() {
		a := [3]string{"a", "b", "c"}
		v := (*[2]string)(up(&a))
		*v = [2]string{"x", "y"}
		w := (*[3]string)(up(v))
		fmt.Println("g7", *w, w == &a)
	})
	try("g8", func() {
		b := fill()
		s := b[:]
		v := (*[8]byte)(s)
		w := (*[4]byte)(up(v))
		w[0] = 50
		fmt.Println("g8", b[0], len(*w))
	})
	try("g9", func() {
		p := new([32]byte)
		v := (*[16]byte)(up(p))
		*p = fill()
		fmt.Println("g9", v[9], *v == [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	})
	try("g10", func() {
		a := [4]uint32{1, 2, 3, 4}
		v := (*[2]uint32)(up(&a))
		b := (*[8]byte)(up(v))
		b[0] = 7
		fmt.Println("g10", a[0], len(b))
	})
}

// arrays holds arrays of arrays, whose inner lengths agree: the outer one is cut, and N is no more than there is.
func arrays() {
	k := [3][3]byte{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	try("outer", func() { v := (*[2][3]byte)(up(&k)); v[1][0] = 50; fmt.Println("outer", len(v), *v, k) })
	try("outerval", func() { v := *(*[1][3]byte)(up(&k)); v[0][0] = 60; fmt.Println("outerval", v, k[0]) })
	try("inner", func() { v := (*[2]byte)(up(&k)); w := (*[3]byte)(up(&k[1])); fmt.Println("inner", *v, *w, w == &k[1]) })
	try("row", func() { v := (*[2]byte)(up(&k[1][1])); v[0] = 70; fmt.Println("row", *v, k[1]) })
	try("deep", func() {
		c := [2][2][2]string{{{"a"}}, {{"b"}}}
		v := (*[1][2][2]string)(up(&c))
		fmt.Println("deep", len(v[0]), *v)
	})
	try("slices", func() { s := [][3]byte{{1}, {2}}; v := *(*[][3]byte)(up(&s)); v[0][0] = 5; fmt.Println("slices", v, s) })
	try("nilinner", func() {
		var n *[2][3]byte
		v := (*[3][2]byte)(up(n))
		fmt.Println("nilinner", v == nil, len(v), len(v[0]))
	})

	// An N larger than everything there is a promise, and the slice says how much is used.
	i, n := 1, 2
	sl := [][3]byte{{1, 2, 3}, {4, 5, 6}}
	try("promise", func() {
		fmt.Println("promise", (*[1 << 16]byte)(up(&k[i][0]))[:n:n], (*[1 << 16]byte)(up(&sl[i][1]))[:n])
	})
	try("bounded", func() { fmt.Println("bounded", (*[6]byte)(up(&k[0][0]))[:n], (*[6]byte)(up(&k[0][0]))[i]) })
	try("promiserow", func() {
		p, q := (*[1 << 16]byte)(up(&sl[0])), (*[1 << 16]byte)(up(&k))
		fmt.Println("promiserow", p[:n:n], q[:n:n])
	})

	samePlace()
}

// samePlace compares the pointers themselves: one Go type at one place is one pointer and one map key, however it was
// made, and two lengths at one place are two types, unequal in an interface. None is read, so the views go2cs refuses to
// read compare like the others.
func samePlace() {
	k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}
	a, b := (*[3][2]byte)(up(&k)), (*[3][2]byte)(up(&k))
	c, back := (*[2][2]byte)(up(&k)), (*[2][3]byte)(up(a))
	flat, flat2, row := (*[6]byte)(up(&k)), (*[6]byte)(up(&k[0][0])), &k[0]
	fmt.Println("same type", a == b, back == &k, flat == flat2, any(a) == any(b), any(back) == any(&k), any(flat) == any(flat2))
	fmt.Println("two types", any(a) == any(&k), any(&k) == any(a), any(c) == any(&k), any(&k) == any(c), any(a) == any(c), any(flat) == any(row), any(row) == any(flat2))
	m := map[any]int{a: 1, c: 2, &k: 3, flat: 4, row: 5}
	fmt.Println("keys", len(m), m[b], m[back], m[c], m[flat2], m[&k[0]])

	s := [32]byte{}
	x, y := (*[16]byte)(up(&s)), (*[16]byte)(s[:])
	fmt.Println("shorter", x == y, any(x) == any(y), any(x) == any(&s), any(&s) == any(x), any((*[32]byte)(up(x))) == any(&s))
	w := [4]string{"a", "b", "c", "d"}
	p, q := (*[2]string)(up(&w)), (*[2]string)(w[:])
	fmt.Println("strings", p == q, any(p) == any(q), any(p) == any(&w), len(map[any]bool{p: true, q: true, &w: true}))
}
