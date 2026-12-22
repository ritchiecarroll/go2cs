package main

import (
	"fmt"
	"unsafe"
)

// Each line passes an expression and, after it, mut(), which changes every variable the expression reads. Go's compiler
// copies some expressions before it runs mut and reads the others after it; order.go in cmd/compile decides which.

type pt struct{ a, b int }
type one struct{ a int64 }
type big struct{ v [40]int }
type ptr struct{ n int }
type strs struct{ s string }

var (
	g    int
	s    string
	b    bool
	by   byte
	f    float64
	c    complex128
	arr  [3]int
	sl   []int
	bs   []byte
	st   pt
	o1   one
	i    any
	ip   any
	e    error
	p    *ptr
	mi   map[string]int
	mb   map[string]bool
	ms   map[string]pt
	mk   map[pt]int
	mo   map[one]int
	ma   map[any]int
	mf   map[float64]int
	mbig map[int]big
	mss  map[strs]int
	marr map[[2]byte]int
	ch   chan int
	fn   func() int
	arr2 [2]byte
	px   *int
	x0   = 100
	x1   = 200
	xs   = []int{1, 2, 3}
)

func reset() {
	g, s, b, by, f, c = 1, "one", true, 1, 1, complex(1, 1)
	arr, sl, bs = [3]int{1, 1, 1}, []int{1, 1, 1}, []byte("one")
	st, o1, i, ip, e, p = pt{1, 1}, one{1}, 1, &ptr{1}, fmt.Errorf("one"), &ptr{1}
	mi, mb, ms = map[string]int{"one": 1, "two": 12}, map[string]bool{"k": true}, map[string]pt{"k": {1, 1}}
	mk = map[pt]int{{1, 1}: 1, {2, 2}: 2, {1, 2}: 12, {2, 1}: 21}
	mo = map[one]int{{1}: 1, {2}: 2}
	ma = map[any]int{1: 1, 2: 2, true: 3, false: 4}
	mf = map[float64]int{1: 1, 2: 2, 3: 3}
	mbig = map[int]big{1: {[40]int{1}}, 2: {[40]int{2}}, 3: {[40]int{3}}}
	mss = map[strs]int{{"one"}: 1, {"two"}: 2}
	marr = map[[2]byte]int{{1, 1}: 1, {2, 2}: 2}
	arr2 = [2]byte{1, 1}
	fn = func() int { return 1 }
	px = &x0
}

func mut() int {
	g, s, b, by, f, c = 2, "two", false, 2, 2, complex(2, 2)
	arr, sl[0], sl[1] = [3]int{2, 2, 2}, 2, 2
	bs[0] = 't'
	st, o1, i, ip, e = pt{2, 2}, one{2}, 2, &ptr{2}, fmt.Errorf("two")
	p.n = 2
	p = &ptr{3}
	mi["one"], mb["k"], ms["k"] = 5, false, pt{2, 2}
	arr2 = [2]byte{2, 2}
	fn = func() int { return 2 }
	px = &x1
	return 0
}

func two[T any](v T, _ int) T { return v }

func show(name string, v ...any) { fmt.Println(append([]any{name}, v...)...) }

func boxed(name string, v any, _ int) { fmt.Println(name, "boxed", v) }

func results() (any, int)         { return g > 1, mut() }
func resultsC() (any, int)        { return c + 1, mut() }
func resultsS() (pt, int)         { return pt{g, g}, mut() }
func resultsA() (any, int)        { return any(g > 1), mut() }
func first(v any, _ int) any      { return v }
func at(q *ptr, _ int) int        { return q.n }
func ifn(n, _ int) int            { return n }
func strn(n string, _ int) string { return n }
func ib(n bool, _ int) bool       { return n }
func ipt(n pt, _ int) pt          { return n }

func main() {
	defer later()
	reset()
	show("and", ib(g == 1 && b, mut()))
	reset()
	show("or", ib(g == 2 || !b, mut()))
	reset()
	boxed("and", g == 1 && b, mut())
	reset()
	show("and in arith", ib((g == 1 && b) == true, mut()))
	reset()
	show("not and", ib(!(g == 1 && b), mut()))
	reset()
	show("compare", ib(g == 1, mut()))
	reset()
	boxed("compare", g == 1, mut())
	reset()
	show("assert pointer", at(ip.(*ptr), mut()))
	reset()
	show("assert int", ifn(i.(int), mut()))
	reset()
	boxed("assert int", i.(int), mut())
	reset()
	boxed("assert pointer", ip.(*ptr).n, mut())
	reset()
	show("assert iface", first(e.(error).Error(), mut()))
	reset()
	show("add", ifn(g+1, mut()))
	reset()
	show("concat", strn(s+"x", mut()))
	reset()
	show("concat6", strn(s+"a"+s+"b"+s+"c"+s, mut()))
	reset()
	show("index map", ifn(mi[s], mut()))
	reset()
	show("index map elem", ifn(mi["one"], mut()))
	reset()
	show("index struct key literal", ifn(mk[pt{g, g}], mut()))
	reset()
	show("index struct key var", ifn(mk[st], mut()))
	reset()
	show("index struct key half", ifn(mk[pt{g, 1}], mut()))
	reset()
	show("index one-word struct var", ifn(mo[o1], mut()))
	reset()
	show("index one-word struct literal", ifn(mo[one{int64(g)}], mut()))
	reset()
	show("index any key", ifn(ma[g], mut()))
	reset()
	show("index any key iface", ifn(ma[i], mut()))
	reset()
	show("index any key bool", ifn(ma[g == 1], mut()))
	reset()
	show("index float key", ifn(mf[f+1], mut()))
	reset()
	show("index float key var", ifn(mf[f], mut()))
	reset()
	show("index big elem", ifn(mbig[g+1].v[0], mut()))
	reset()
	show("index big elem var", ifn(mbig[g].v[0], mut()))
	reset()
	show("index string struct key", ifn(mss[strs{s}], mut()))
	reset()
	show("index bytes struct key", ifn(mss[strs{string(bs)}], mut()))
	reset()
	show("index bytes key", ifn(mi[string(bs)], mut()))
	reset()
	show("index array key literal", ifn(marr[[2]byte{by, by}], mut()))
	reset()
	show("index array key var", ifn(marr[arr2], mut()))
	reset()
	show("index slice", ifn(sl[g-1], mut()))
	reset()
	show("index array", ifn(arr[g], mut()))
	reset()
	show("index string", int(two(s[g-1], mut())))
	reset()
	show("bytes to string", strn(string(bs), mut()))
	reset()
	show("string to bytes", string(two([]byte(s), mut())))
	reset()
	show("slice to array", two([3]int(sl), mut()))
	reset()
	show("slice to array ptr", two((*[3]int)(sl), mut())[0])
	reset()
	show("convert", int(two(int64(g), mut())))
	reset()
	show("struct literal", ipt(pt{g, g}, mut()))
	reset()
	show("array literal", two([2]int{g, g}, mut()))
	reset()
	show("slice literal", two([]int{g, g}, mut()))
	reset()
	show("pointer literal", two(&pt{g, g}, mut()).a)
	reset()
	show("map literal", two(map[string]int{"k": g}, mut()))
	reset()
	show("map literal const key", two(map[int]string{g: "k"}, mut()))
	reset()
	show("struct compare literal", ib(pt{g, g} == pt{1, 1}, mut()))
	reset()
	show("struct compare var", ib(st == pt{1, 1}, mut()))
	reset()
	show("struct compare map elem", ib(ms["k"] == pt{1, 1}, mut()))
	reset()
	show("array compare literal", ib([2]int{g, g} == [2]int{1, 1}, mut()))
	reset()
	show("array compare var", ib(arr == [3]int{1, 1, 1}, mut()))
	reset()
	show("iface compare", ib(i == any(1), mut()))
	reset()
	show("iface compare concrete", ib(i == 1, mut()))
	reset()
	show("iface compare bool", ib(any(true) == (g == 1), mut()))
	reset()
	show("iface compare struct literal", ib(any(pt{1, 1}) == pt{g, g}, mut()))
	reset()
	show("string compare", ib(s == "one", mut()))
	reset()
	show("string compare bytes", ib(string(bs) == "one", mut()))
	reset()
	show("len", ifn(len(s)+g, mut()))
	reset()
	show("min", ifn(min(g, 5), mut()))
	reset()
	show("max typed", ifn(max(g, 0), mut()))
	reset()
	show("real", int(two(real(c), mut())))
	reset()
	show("complex", two(complex(f, f), mut()))
	reset()
	show("append", two(append([]int(nil), g), mut()))
	reset()
	show("new", *two(new(int), mut()))
	reset()
	show("deref", ifn(*px, mut()))
	reset()
	show("field through pointer", ifn(p.n, mut()))
	reset()
	show("address of element", *two(&sl[g-1], mut()))
	reset()
	show("address of array element", *two(&arr[g], mut()))
	reset()
	show("func value", two(fn, mut())())
	reset()
	show("closure", two(func() int { return g }, mut())())
	reset()
	show("unsafe slice", len(two(unsafe.Slice(&xs[0], g), mut())))
	reset()
	show("unsafe string", len(two(unsafe.String(&[]byte("ab")[0], g), mut())))
	reset()
	show("unsafe add", two(uintptr(g), mut()))
	reset()
	show("shift", ifn(g<<g, mut()))
	reset()
	show("division", ifn(10/g, mut()))
	reset()
	show("negate", ifn(-g, mut()))
	reset()
	show("not", ib(!b, mut()))
	reset()
	show("any conversion int", first(any(g), mut()))
	reset()
	show("any conversion bool", first(any(g == 1), mut()))
	reset()
	show("any conversion struct", first(any(pt{g, g}), mut()))
	reset()
	show("rune string", strn(string(rune(64+g)), mut()))
	reset()
	show("runes len", ifn(len([]rune(s))+g, mut()))
	reset()
	boxed("map elem bool", mb["k"], mut())
	reset()
	boxed("map elem struct", ms["k"], mut())
	reset()
	boxed("map elem struct field", ms["k"].a, mut())
	reset()
	boxed("map elem int", mi["one"], mut())
	reset()
	boxed("complex var", c, mut())
	reset()
	boxed("complex expr", c+1, mut())
	reset()
	boxed("complex64 expr", complex64(c), mut())
	reset()
	boxed("float expr", f+1, mut())
	reset()
	boxed("int expr", g+1, mut())
	reset()
	boxed("byte expr", by+1, mut())
	reset()
	boxed("byte var", by, mut())
	reset()
	boxed("int8 conv", int8(g), mut())
	reset()
	boxed("int16 conv", int16(g), mut())
	reset()
	boxed("string expr", s+"x", mut())
	reset()
	boxed("bool var", b, mut())
	reset()
	boxed("not", !b, mut())
	reset()
	boxed("struct var", st, mut())
	reset()
	boxed("struct literal", pt{g, g}, mut())
	reset()
	boxed("one struct literal", one{int64(g)}, mut())
	reset()
	boxed("struct conv", struct{ a, b int }(st), mut())
	reset()
	boxed("array var", arr, mut())
	reset()
	boxed("array literal", [2]int{g, g}, mut())
	reset()
	boxed("array elem", arr[g], mut())
	reset()
	boxed("slice var", sl[:1], mut())
	reset()
	boxed("slice literal", []int{g, g}, mut())
	reset()
	boxed("map literal", map[string]int{"k": g}, mut())
	reset()
	boxed("pointer literal", *(&pt{g, g}), mut())
	reset()
	boxed("error", e, mut())
	reset()
	boxed("error conv", any(e), mut())
	reset()
	boxed("deref", *px, mut())
	reset()
	boxed("deref struct", (*p).n, mut())
	reset()
	boxed("string index", s[0], mut())
	reset()
	boxed("slice to array", [3]int(sl), mut())
	reset()
	boxed("func call elem", sl[0], mut())
	reset()
	boxed("named string conv", name(s), mut())
	reset()
	boxed("uintptr conv", uintptr(g), mut())
	reset()
	boxed("rune conv", rune(g), mut())
	reset()
	boxed("field", st.a, mut())
	reset()
	boxed("pointer elem", *first(&sl[g-1], mut()).(*int), 0)
	reset()
	boxed("pointer conv", (*ptr2)(p).n, mut())
	reset()
	boxed("pointer conv whole", first((*ptr2)(p), mut()).(*ptr2).n, 0)
	reset()
	boxed("pointer whole", first(p, mut()).(*ptr).n, 0)
	reset()
	r, _ := results()
	show("return bool as any", r)
	reset()
	r, _ = resultsC()
	show("return complex as any", r)
	reset()
	r, _ = resultsA()
	show("return any(bool)", r)
	reset()
	q, _ := resultsS()
	show("return struct", q)
	var z any
	var n int
	reset()
	z, n = g == 1, mut()
	show("assign bool to any", z)
	_ = n
	reset()
	z, n = pt{g, g}, mut()
	show("assign struct to any", z)
	reset()
	z, n = g, mut()
	show("assign int to any", z)
	reset()
	list := []any{g == 1, mut(), g}
	show("list", list)
	reset()
	kv := map[any]int{g == 1: mut()}
	show("map key", kv)
	reset()
	kv[g == 1] = mut()
	show("store key", len(kv))
	reset()
	chz := make(chan pair, 1)
	chz <- pair{g == 1, mut()}
	show("send", (<-chz).v)
}

type ptr2 ptr
type name string
type pair struct {
	v any
	n int
}

type flags struct {
	on   bool
	next *flags
}

func later() {
	reset()
	fl := &flags{on: true, next: &flags{}}
	off := func() int { fl.on = false; fl = fl.next; return 0 }
	show("and field", ib(fl.on && g == 1, off()))
	fl = &flags{on: true, next: &flags{}}
	show("nested and", ib((fl.on && g == 1) || (b && fl.on), off()))
	fl = &flags{on: true, next: &flags{}}
	if (fl.on && g == 1) == (off() == 0) {
		show("if and", 1)
	}
	fl = &flags{on: true, next: &flags{}}
	show("short circuit", ib(fl.next.next != nil && fl.next.next.on, off()))
	reset()
	show("divide in compare", func() (r any) {
		defer func() { r = fmt.Sprint(recover(), g) }()
		g = 0
		return ib(pt{10 / g, 1} == st, mut())
	}())
	reset()
	boxed("elem of map elem", map[string][2]bool{"a": {b, b}}["a"][0], mut())
	reset()
	boxed("two conv", ptr2(*p), mut())
	reset()
	x, y := i.(int), mut()
	show("int assert pair", x+y)
	reset()
	q, _ := ip.(*ptr), mut()
	show("pointer assert pair", q.n)
	reset()
	var w, k any = b && g == 1, mut()
	show("var spec", w, k)
	reset()
	mk[pt{g, g}] += mut()
	show("op store", len(mk))
	reset()
	mk[pt{g, 7}] = mut()
	show("struct key store", mk[pt{1, 7}] == 0 && len(mk) == 5)
	reset()
	mi[s], g = mut(), g+1
	show("string key store", len(mi), g)
	c := make(chan any, 1)
	reset()
	c <- pt{g, mut()}
	show("send struct", <-c)
	reset()
	go func(v any, _ int) { c <- v }(g == 1, mut())
	show("go", <-c)
	reset()
	func() { defer func(v any, _ int) { show("defer", v) }(g == 1, mut()) }()
	reset()
	show("new of a value", *two(new(g), mut()), *two(new(g+1), mut()))
	reset()
	show("generic", key(mk, st, mut), eq(st, mut))
	reset()
	fmt.Println(g == 1, &pt{g, 1}, len(c), i, ip.(*ptr).n, mut(), g == 1)
}

func key[K comparable](m map[K]int, k K, f func() int) int { return m[k] + f() }

func eq[K comparable](k K, f func() int) bool { return ib(k == k, f()) }
