// ArrayLengthUnevaluated guards len, cap and index-only range over an array Go does not evaluate. The length is part of
// the type, so `len(h.a)` is 4 for a nil h, where the C# read of h.a panics. An operand that calls a function or
// receives is evaluated, and so is one ranged for its values.
package main

import (
	"fmt"
	"unsafe"
)

type hdr struct {
	a   [4]int
	in  inner
	p   *inner
	m   [2][3]string
	nam arr
	s   []int
}
type inner struct {
	x int
	b [5]byte
	q *[7]int
}
type arr [6]int
type gen[T any] struct{ g [3]T }
type emb struct{ *inner }

func (h *hdr) length() int { return len(h.a) }

func (h *hdr) sum() (n int) {
	for i := range h.a {
		n += i
	}
	return n
}

// The function has read through h before some of these, on every path or on one only.
func after(h *hdr, first bool, other *hdr) (n int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("after", first, "n", n, r)
		}
	}()
	if first {
		n = len(h.s)
	}
	n += len(h.a)
	if h != nil && len(h.s) == 0 {
		n += len(h.a)
	} else {
		n += len(h.a) * 10
	}
	f := func() int { return h.in.x }
	n += len(h.in.b)
	n += cap(h.in.b)
	for i := 0; i < 2; i++ {
		n += len(h.a)
	}
	n += f()
	n += len(h.a) * 100
	h = other
	n += len(h.a) * 1000
	return n
}

func skip(h *hdr) int {
	n := 0
	if h == nil {
		goto done
	}
	n = h.in.x
done:
	return n + len(h.a)
}

// The read of h.in.x may not run, and the one ahead of the literal always has.
func guarded(h *hdr) (int, func() int) {
	if h != nil && h.in.x > 0 || h == nil {
		return len(h.a), func() int { return len(h.nam) }
	}
	n := h.in.x
	return n, func() int { return len(h.nam) }
}

func either(h *hdr) int {
	if h != nil && h.in.x > 0 {
		return -1
	}
	return len(h.a) + len(h.m[len(h.a)-3])
}

func first(h *hdr) bool { return len(h.a) == 4 && h.in.x == 0 && len(h.in.b) == 5 }

type table [][3]int

func calls() *hdr { fmt.Print("called "); return nil }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic", r)
		}
	}()
	f()
}

func main() {
	var h *hdr
	var pa *[9]int
	var ph **hdr
	var g *gen[string]
	var e emb
	var tab table
	var mp map[string]*hdr
	var an any
	var hs []*hdr = make([]*hdr, 1)
	try("len", func() { fmt.Println(len(h.a), cap(h.a), len((*h).a), len(h.in.b), len(h.m), len(h.m[0]), len(h.nam)) })
	try("range", func() {
		for i := range h.a {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("nested", func() {
		n := 0
		for i := range h.in.b {
			n += i
		}
		for range h.nam {
			n++
		}
		for i := range h.m[1] {
			n += i
		}
		for i := range h.a {
			n += i
		}
		fmt.Println(n)
	})
	try("ptr", func() {
		fmt.Println(len(pa), cap(pa), len(*pa))
		for i := range pa {
			fmt.Print(i, " ")
		}
		for i := range *pa {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("generic", func() { fmt.Println(len(g.g)) })
	try("ptr field", func() { fmt.Println(len(h.p.b)) })
	try("ptr field q", func() { fmt.Println(len(h.p.q), len(*h.p.q)) })
	try("double", func() { fmt.Println(len((*ph).a), len((**ph).a)) })
	try("embedded", func() { fmt.Println(len(e.b)) })
	try("elem", func() { fmt.Println(len(hs[0].a), len(hs[5].a)) })
	try("call", func() { fmt.Println(len(calls().a)) })
	try("range call", func() {
		for i := range calls().a {
			fmt.Print(i, " ")
		}
		fmt.Println()
	})
	try("range value", func() {
		for i, v := range h.a {
			fmt.Print(i, v, " ")
		}
		fmt.Println()
	})
	try("slice", func() { fmt.Println(len(h.s)) })
	try("elemread", func() { fmt.Println(len(h.a[1:2])) })
	const c = len(hdr{}.a)
	const c2 = len([3]int{})
	fmt.Println(c, c2)
	var arr2 [len(h.a)]int
	type local [len(h.a) + 1]int
	var bytes [unsafe.Sizeof(arr2)]byte
	fmt.Println(len(arr2), local{}, len(bytes))
	x := &hdr{}
	x.a[2] = 5
	fmt.Println(len(x.a), x.a, len(x.in.b), len(x.a[1:3]))
	for i := range x.a {
		x.a[i]++
	}
	fmt.Println(x.a)
	try("receiver", func() { fmt.Println(h.length(), h.sum(), x.length(), x.sum()) })
	try("table", func() { fmt.Println(len(tab[0]), len(mp["a"].a), len(an.(*hdr).a)) })
	try("slice to array", func() { fmt.Println(len([2]int([]int(nil)))) })
	fmt.Println(after(x, true, nil), after(nil, false, x))
	fmt.Println(after(nil, true, x), skip(nil), skip(x), first(x))
	gn, gf := guarded(nil)
	xn, xf := guarded(x)
	fmt.Println(gn, gf(), xn, xf(), either(nil), either(x))
	try("first", func() { fmt.Println(first(nil)) })
	one(&[9]int{}, 40, 1<<40)
	one(nil, 3, 5)
	behindCalls()
}

func id[T any](v T) T     { return v }
func two[T any](a, b T) T { return b }
func kind(v any) string {
	switch v.(type) {
	case int:
		return "int"
	case int32:
		return "int32"
	}
	return "?"
}

type count int

// one checks the type of the constant: Go's is an int, and a bare C# literal is an int32.
func one(p *[9]int, sh uint, big int) {
	x := len(p)
	fmt.Printf("%T %v\n", x, x)
	x = len(p) << sh
	fmt.Println(x, len(p)<<sh, len(p)*big, -len(p)*big, len(p)*len(p)*big)
	y := len(p) << sh
	z := len(p) * 1000000000 * 10
	var a any = len(p)
	fmt.Println(y, z, kind(a), kind(len(p)), kind(id(len(p))))
	fmt.Printf("%T %T %T\n", len(p), id(len(p)), two(len(p), big))
	s := []any{len(p), cap(p)}
	fmt.Println(kind(s[0]), kind(s[1]), max(len(p), big), min(len(p), big))
	m := map[any]int{len(p): 1}
	fmt.Println(m[9], count(len(p))<<sh, uint64(len(p))<<sh, int8(len(p)), ^len(p)<<sh, float64(len(p))/2)
	f := func() int { return len(p) }
	g := func() any { return len(p) }
	fmt.Println(f()<<sh, kind(g()), len(p)/2, len(p)%4, len(p) == 9, a == len(p), a == any(big))
	n, k := len(p), cap(p)
	n <<= sh
	fmt.Println(n, k<<sh)
	q := []int{len(p) - 1, len(p) - big}
	fmt.Println(q, uint32(len(p)<<sh), (len(p)<<sh)>>sh)
	var arr [len(p)]int
	fmt.Println(len(arr))
	switch len(p) {
	case 9:
		fmt.Println("nine")
	}
	for i := len(p); i > 7; i-- {
		fmt.Printf("%T ", i)
	}
	const c = len(p) * 2
	fmt.Println(c)
	ch := make(chan any, 1)
	ch <- len(p)
	fmt.Println(kind(<-ch))
	defer fmt.Printf("%T\n", len(p))
}
