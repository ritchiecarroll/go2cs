package main

import (
	"fmt"
	"unsafe"
)

type in struct{ b [3]byte }
type hdr struct {
	a  [4]int
	m  [2][5]int
	in in
	p  *in
	s  [][6]int
	n  int
}
type emb struct {
	*hdr
	z int
}
type named [7]string
type nn struct{ v named }
type gen[T any] struct{ a [3]T }

func calls(s string) *hdr { fmt.Print("call ", s, "; "); return nil }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	v := f()
	fmt.Printf("%s %T %v\n", name, v, v)
}

func shiftv(h *hdr, k uint) int   { return len(h.a) << k }
func bigshift(h *hdr) int64       { return int64(len(h.a)) << 40 }
func shiftnv(h *hdr, k uint) int  { return len(h.a) << k >> 1 }
func ret2(h *hdr) (int, any)      { return len(h.a), cap(h.in.b) }
func ret(h *hdr) int              { return len(h.a) - 1 }
func retF(h *hdr) float64         { return float64(len(h.a)) / 8 }
func vari(xs ...any) string       { return fmt.Sprintf("%T%v", xs[0], xs) }
func gener[T any](x T) string     { return fmt.Sprintf("%T", x) }
func pair[T any](x, y T) string   { return fmt.Sprintf("%T", y) }
func genlen[T any](g *gen[T]) int { return len(g.a) + cap(g.a) }
func size(h *hdr) uintptr         { return uintptr(len(h.a)) * unsafe.Sizeof(h.a[0]) }
func condRead(h *hdr, b bool) (r int) {
	if b && h.n > 0 {
		r = 1
	}
	return r + len(h.a)
}
func rangeCount(h *hdr) (c int) {
	for range h.a {
		c++
	}
	for i := range h.m {
		c += i * 10
	}
	for i := range h.m[1] {
		c += i * 100
	}
	for i := range h.p.b {
		c += i * 1000
	}
	return
}
func rangeAssign(h *hdr) int {
	var i int
	for i = range h.a {
	}
	return i
}
func rangeU(h *hdr) (s []any) {
	for i := range h.in.b {
		s = append(s, i)
		defer func() { _ = i }()
	}
	return
}
func rangeVal(h *hdr) (c int) {
	for _, v := range h.a {
		c += v
	}
	return
}
func rangeBlank(h *hdr) (c int) {
	for i, _ := range h.a {
		c += i
	}
	for _, _ = range h.a {
		c++
	}
	for _ = range h.a {
		c++
	}
	return
}

func main() {
	var h *hdr
	var e emb
	var pe *emb
	var pa *[9]int
	var pp **hdr
	var n *nn
	var sl []hdr
	var ps []*hdr
	var mp map[string]*hdr
	var x any
	k := 7
	try("a", func() any { return len(h.a) })
	try("cap", func() any { return cap(h.a) })
	try("m", func() any { return len(h.m) })
	try("m1", func() any { return len(h.m[1]) })
	try("mk", func() any { return len(h.m[k]) })
	try("in", func() any { return len(h.in.b) })
	try("p", func() any { return len(h.p.b) })
	try("s", func() any { return len(h.s[k]) })
	try("emb", func() any { return len(e.a) })
	try("pemb", func() any { return len(pe.a) })
	try("*pa", func() any { return len(*pa) })
	try("pa", func() any { return len(pa) })
	try("(*pa)", func() any { return cap((*pa)) })
	try("**pp", func() any { return len((**pp).a) })
	try("(*pp).a", func() any { return len((*pp).a) })
	try("named", func() any { return len(n.v) })
	try("sl", func() any { return len(sl[3].a) })
	try("ps", func() any { return len(ps[3].a) })
	try("mp", func() any { return len(mp["q"].a) })
	try("assert", func() any { return len(x.([8]int)) })
	try("assertp", func() any { return len(x.(*hdr).a) })
	try("conv", func() any { return len([3]int(ps2())) })
	try("div", func() any { z := 0; return len(h.m[1/(z+1)]) })
	try("call", func() any { return len(calls("a").a) })
	try("callidx", func() any { return len(h.m[f1()]) })
	try("lit", func() any { return len([2]int{k, f1()}) })
	try("add", func() any { return len(h.a) + k })
	try("sum", func() any { return len(h.a) + cap(h.in.b)*2 })
	try("neg", func() any { return -len(h.a) })
	try("cmp", func() any { return len(h.a) == 4 })
	try("cmpv", func() any { return len(h.a) > k })
	try("conv64", func() any { return int64(len(h.a)) })
	try("u8", func() any { return byte(len(h.a)) })
	try("f", func() any { return float64(len(h.a)) / 3 })
	try("shift", func() any { return shiftv(h, 40) })
	try("shiftn", func() any { return shiftnv(h, 61) })
	try("bigshift", func() any { return bigshift(h) })
	try("ret", func() any { return ret(h) })
	try("ret2", func() any { a, b := ret2(h); return fmt.Sprintf("%T %T", a, b) })
	try("retF", func() any { return retF(h) })
	try("vari", func() any { return vari(len(h.a), len(h.in.b)) })
	try("gener", func() any { return gener(len(h.a)) + pair(len(h.a), len(h.in.b)) + gener(len(h.a)-1) })
	try("genlen", func() any { return genlen[string](nil) })
	try("size", func() any { return size(h) })
	try("cond", func() any { return condRead(h, false) })
	try("condT", func() any { return condRead(h, true) })
	try("range", func() any { return rangeCount(h) })
	try("rangeAssign", func() any { return rangeAssign(h) })
	try("rangeU", func() any { return fmt.Sprintf("%T %v", rangeU(h)[0], rangeU(h)) })
	try("rangeVal", func() any { return rangeVal(h) })
	try("rangeBlank", func() any { return rangeBlank(h) })
	try("map", func() any { return map[int]string{len(h.a): "x"}[4] })
	try("mapany", func() any { return map[any]string{len(h.a): "x"}[4] })
	try("slice", func() any { return []any{len(h.a)}[0] })
	try("idx", func() any { return []string{"a", "b", "c", "d", "e"}[len(h.a)] })
	try("slc", func() any { q := "abcdefgh"; return q[len(h.in.b):len(h.a)] })
	try("arr", func() any { return [len(h.a)]int{} })
	try("make", func() any { return make([]int, len(h.a), len(h.m)*8) })
	try("chan", func() any { c := make(chan any, 1); c <- len(h.a); return <-c })
	try("switch", func() any {
		switch any(k - 3) {
		case len(h.a):
			return "four"
		}
		return "other"
	})
	try("struct", func() any { return struct{ N any }{len(h.a)} })
	try("closure", func() any { g := func() int { return len(h.a) }; return g() })
	try("var", func() any {
		var v = len(h.a)
		var w, y any = len(h.a), len(h.m)
		v <<= 40
		return fmt.Sprintf("%T %v %T %T", v, v, w, y)
	})
	try("define", func() any { v, w := len(h.a), len(h.in.b); v <<= 33; w--; return fmt.Sprint(v, w) })
	try("max", func() any { return max(len(h.a), len(h.in.b), k) })
	try("complex", func() any { return complex(float64(len(h.a)), 1) })
	try("rune", func() any { return string(rune(len(h.a) + 'a')) })
	try("print", func() any { return fmt.Sprintf("%d %x %T", len(h.a), len(h.m), len(h.a)*len(h.m)) })
	try("mod", func() any { return k % len(h.a) })
	try("xor", func() any { return ^len(h.a) & k })
	try("over", func() any { return len(h.a) * 1000000000 })
	try("over2", func() any { return len(h.a)*k*1000000000 + len(h.a) })
}

func f1() int    { fmt.Print("f1; "); return 1 }
func ps2() []int { return nil }
