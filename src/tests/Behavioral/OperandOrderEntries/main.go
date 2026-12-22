package main

import "fmt"

// Each line reads something and calls b(), which changes it: in a map literal's entries, in the arguments of a call that
// returns two values, in a comma-ok form, in a slice's bounds, in a boxed map element, and in a switch over an array.
// gc writes a map literal that holds a call as `m[k] = v`, entry by entry, so the key is read after the entry's call.
//
// b is not inlined: gc runs an inlined call whose result a map literal boxes ahead of the literal's other entries, so
// what `map[string]any{"x": x, "b": b()}` holds would depend on the compiler's flags.

type arr [2]int
type pt struct{ a, b int }

var (
	x   = 1
	ax  = arr{1, 2}
	sx  = []int{1, 2, 3}
	px  = &pt{1, 2}
	mk  = map[string]int{"k": 1}
	ms  = map[string]pt{"k": {1, 2}}
	mm  = map[string]map[int]int{"k": {1: 1}}
	big = make([]int, 200)
	str = string(make([]byte, 200))
	ba  [200]int
	bp  = &ba
	t   pt
)

func reset() {
	x, ax, sx, px, mk, ms, t = 1, arr{1, 2}, []int{1, 2, 3}, &pt{1, 2}, map[string]int{"k": 1}, map[string]pt{"k": {1, 2}}, pt{1, 2}
	mm = map[string]map[int]int{"k": {1: 1}}
}

//go:noinline
func b() int {
	x = 11
	ax[0] = 11
	sx = []int{2, 3, 4}
	px.a = 11
	mk["k"] = 11
	ms["k"] = pt{11, 12}
	mm["k"] = map[int]int{2: 2}
	t.a = 11
	return 100
}

//go:noinline
func bn() int { return b() }

func ba2() arr { b(); return arr{100, 100} }

func retTwo[A, B any](a A, b B) (A, B) { return a, b }
func ret2(a, b int) (int, int)         { return a, b }
func outs(v ...any)                    { fmt.Println(v...) }
func anyTwo(a, b any)                  { fmt.Println(a, b) }
func ptwo(a pt, n int)                 { fmt.Println(a, n) }

func do(name string, f func()) {
	reset()
	fmt.Print(name, ": ")
	f()
}

func main() {
	do("key", func() { fmt.Println(map[int]int{x: b()}) })
	do("key noinline", func() { fmt.Println(map[int]int{x: bn()}) })
	do("key field", func() { fmt.Println(map[int]int{px.a: b()}) })
	do("key expr", func() { fmt.Println(map[int]int{x + 1: b()}) })
	do("key any", func() { fmt.Println(map[any]int{x: b()}) })
	do("key struct", func() { fmt.Println(map[pt]int{t: b()}) })
	do("key struct lit", func() { fmt.Println(map[pt]int{{x, x}: b()}) })
	do("two entries", func() { fmt.Println(map[int]int{x: 1, 7: b(), x + 1: 3}) })
	do("value before", func() { fmt.Println(map[int]int{1: x, 2: b(), 3: x}) })
	do("value in entry", func() { fmt.Println(map[int]int{b(): x, 3: x}) })
	do("value arith", func() { fmt.Println(map[int]int{1: x + b(), 3: x}) })
	do("boxed value", func() { fmt.Println(map[string]any{"x": x, "b": b()}) })
	do("boxed value noinline", func() { fmt.Println(map[string]any{"x": x, "b": bn()}) })
	do("boxed bool", func() { fmt.Println(map[string]any{"x": x == 1, "b": b()}) })
	do("boxed struct", func() { fmt.Println(map[string]any{"x": t, "b": b()}) })
	do("boxed string", func() { fmt.Println(map[string]any{"x": px.a, "b": b(), "c": x}) })
	do("boxed reversed", func() { fmt.Println(map[string]any{"b": b(), "x": x}) })
	do("boxed and int", func() { fmt.Println(map[string]any{"x": x, "y": x + 1, "b": b()}) })
	do("boxed explicit", func() { fmt.Println(map[string]any{"x": any(x), "b": b()}) })
	do("boxed single call", func() { m := map[string]any{"x": x, "b": b()}; fmt.Println(m["x"]) })
	do("boxed small", func() { fmt.Println(map[int]any{1: x, 2: b()}) })
	do("struct value", func() { fmt.Println(map[int]pt{1: t, 2: {b(), 1}}) })
	do("struct elided", func() { fmt.Println(map[int]pt{1: {x, x}, 2: {b(), x}}) })
	do("slice value", func() { fmt.Println(map[int][]int{1: {x}, 2: {b(), x}}) })
	do("string value", func() { fmt.Println(map[int]string{1: str[:x-1], 2: fmt.Sprint(b())}) })
	do("literal then call", func() { fmt.Println(map[int]int{1: x, 2: 3}, b()) })
	do("literal with call then call", func() { fmt.Println(map[int]int{x: b()}, bn(), x) })
	do("new", func() { fmt.Println(*new(x) + b()) })
	do("rettwo generic", func() { v, w := retTwo(x, b()); fmt.Println(v, w) })
	do("rettwo plain", func() { v, w := ret2(x, b()); fmt.Println(v, w) })
	do("rettwo struct", func() { v, w := retTwo(t, b()); fmt.Println(v, w) })
	do("rettwo var", func() { var v, w = retTwo(x, b()); fmt.Println(v, w) })
	do("rettwo assign", func() { var v, w int; v, w = ret2(x, b()); fmt.Println(v, w) })
	do("rettwo map elem", func() { v, w := retTwo(ms["k"], b()); fmt.Println(v, w) })
	do("rettwo to elements", func() { sx[0], sx[1] = ret2(x, b()); fmt.Println(sx) })
	do("rettwo to field", func() { t.a, t.b = ret2(px.a, b()); fmt.Println(t) })
	do("rettwo if", func() {
		if v, w := ret2(x, b()); v > 0 {
			fmt.Println(v, w)
		}
	})
	do("array elem of conv", func() { fmt.Println([2]int(sx)[0] + b()) })
	do("switch array", func() {
		switch ax {
		case ba2():
			fmt.Println("call")
		case arr{1, 2}:
			fmt.Println("old")
		default:
			fmt.Println("default")
		}
	})
	do("switch struct", func() {
		switch t {
		case pt{b(), 0}:
			fmt.Println("call")
		case pt{1, 2}:
			fmt.Println("old")
		default:
			fmt.Println("default")
		}
	})
	do("switch array no call", func() {
		switch ax {
		case arr{1, 2}:
			ax[0] = 5
			fmt.Println("old")
		}
	})
	do("len slice", func() { fmt.Println(len(big[px.a:b()]), len(big[x:b()]), cap(big[t.a:t.a+b():t.a+b()+t.a])) })
	do("len string", func() { fmt.Println(len(str[mk["k"]:b()])) })
	do("len array", func() { fmt.Println(len(ba[sx[0]:b()])) })
	do("len array pointer", func() { fmt.Println(len((*bp)[px.a:b()]), len(bp[px.a:b()])) })
	do("elem of slice", func() { big[1], big[11] = 1000, 11000; fmt.Println(big[px.a:b()][0]) })
	do("outs", func() { outs(ms["k"], b(), ms["k"]) })
	do("outs map", func() { outs(mm["k"], b(), mm["k"]) })
	do("anytwo", func() { anyTwo(ms["k"], b()) })
	do("list any", func() { fmt.Println([]any{ms["k"], b(), ms["k"]}) })
	do("ptwo", func() { ptwo(ms["k"], b()) })
	do("store key", func() { q := map[pt]int{}; q[ms["k"]] = b(); fmt.Println(q) })
	do("comma ok", func() { q := map[int]int{1: 5, 11: 6}; v, ok := q[x+b()-b()]; fmt.Println(v, ok) })
}

func init() {
	do("bytes to string", func() {
		s := []byte("abc")
		fill := func() int { s2 := s; s2[0] = 'X'; return 1 }
		fmt.Println(string(s), fill())
		l := []byte("abc")
		p := func(q []byte) int { q[0] = 'Y'; return 1 }
		fmt.Println(string(l), p(l))
		fmt.Println(len(string(l)+"z"), string(l) == "Ybc", p(l))
	})
	do("slice to array local", func() {
		l := []int{1, 2}
		p := func(q []int) int { q[0] = 9; return 1 }
		fmt.Println([2]int(l)[0]+p(l), [2]int(l))
	})
	do("nested map literal", func() { fmt.Println(map[int]map[int]int{x: {x: b()}, 3: {4: x}}) })
	do("literal in entry", func() { fmt.Println(map[int][]int{x: {x, b()}, 5: {x}}) })
	do("array value in entry", func() { fmt.Println(map[int]arr{1: ax, 2: ba2(), x: ax, 7: {x, b()}}) })
	do("array values two calls", func() { fmt.Println(map[int]arr{x: ba2(), 2: ax, 3: {b(), x}, 4: ax}) })
	do("entry after a call", func() { fmt.Println(b(), map[int]int{x: b(), 2: x}, x) })
	do("two misordered", func() {
		n := 0
		f := func() int { n++; return n }
		m := map[int]int{n: f(), n + 10: f(), n + 20: n}
		fmt.Println(m, n)
	})
	do("assigned literal", func() { m := map[int]int{x: b()}; fmt.Println(m) })
	do("returned literal", func() { fmt.Println(func() map[int]int { return map[int]int{x: b()} }()) })
	do("ranged literal", func() {
		for k, v := range map[int]int{x: b()} {
			fmt.Println(k, v)
		}
	})
	do("cond literal", func() {
		if len(map[int]int{x: b()}) == 1 && x > 1 {
			fmt.Println("yes")
		}
	})
	do("var literal", func() { var m = map[int]any{x: b(), 3: x}; fmt.Println(m) })
	do("defer literal", func() { defer fmt.Println(map[int]int{x: b()}) })
	do("literal spread", func() { fmt.Println(map[int]int{x: sum(two())}) })
	do("pair conv", func() { fmt.Println(pair([2]int(sx), [2]int{b()})) })
	do("switch struct with array", func() {
		type h struct{ a arr }
		v := h{arr{1, 2}}
		w := func() h { v.a[0] = 7; return h{} }
		switch v {
		case w():
			fmt.Println("call")
		case h{arr{1, 2}}:
			fmt.Println("old")
		default:
			fmt.Println("default")
		}
		switch v.a {
		case w().a:
			fmt.Println("call")
			fallthrough
		case arr{7, 2}:
			fmt.Println("seven")
		}
	})
}

func two() (int, int)         { x = 11; return 1, 2 }
func sum(a, b int) int        { return a + b }
func pair(a, b [2]int) [2]int { return [2]int{a[0], b[0]} }
