package main

import (
	"fmt"
	"strings"
)

var log string
var x, y int
var a [8]int
var sl = make([]int, 8)
var c = make(chan int, 400)
var m = map[int]int{}
var mp = map[string]*S{"tk": {}}
var ifc any

type S struct {
	v   int
	arr [4]int
	p   *S
	m   map[int]int
}
type T struct{ a, b, c int }
type I interface{ sum(a, b int) int }

func (s *S) sum(a, b int) int { log += "M"; return a + b }
func (s S) val(a int) int     { log += "V"; return a }
func (s *S) next(n int) *S    { log += "N"; return s }

var s = S{m: map[int]int{}}

func f(n int) *int          { log += "f"; return &x }
func i(n int) int           { log += "i"; return n }
func j(n int) int           { log += "j"; return n }
func ps() *S                { log += "p"; return &s }
func vs() S                 { log += "v"; return s }
func is() I                 { log += "I"; return &s }
func an() any               { log += "A"; return &s }
func g() chan int           { log += "g"; c <- 1; return c }
func gm() map[int]int       { log += "m"; return m }
func gs() []int             { log += "s"; return sl }
func gc() chan int          { log += "h"; return c }
func fn() func(int, int) int { log += "F"; return func(a, b int) int { log += "x"; return a + b } }
func one(ch chan int) int   { v := <-ch; log += "o"; return v }
func str(ch chan int) string { <-ch; log += "S"; return "s" }
func st() string            { log += "t"; return "t" }
func two(ch chan int) (int, int) { v := <-ch; log += "2"; return v, v }
func b(ch chan int) bool    { v := <-ch; log += "b"; return v == 1 }
func vari(a ...int) int     { log += "w"; return len(a) }
func add(a, b, c int) int   { log += "a"; return a + b + c }
func show(what string)      { fmt.Println(what, log); log = "" }
func ret() (int, int, int)  { return i(1), one(g()), j(2) }
func retn() (r int, e error) {
	defer func() { log += "D" }()
	*f(1), r = one(g()), i(1)
	return i(1) + one(g()), nil
}

func main() {
	var ok bool
	_ = add(i(1), one(g()), j(1)); show("args")
	_ = add(i(1), <-g(), j(one(g()))); show("args nested")
	_ = i(1) + one(g()) + j(1); show("binary")
	_ = st() + str(g()) + st(); show("concat")
	_ = T{i(1), one(g()), j(1)}; show("struct")
	_ = &T{a: i(1), c: one(g()), b: j(1)}; show("keyed")
	_ = []int{i(1), one(g()), j(1)}; show("slice lit")
	_ = [3]int{i(1), <-g(), j(1)}; show("array lit")
	_ = map[int]int{i(1): one(g()), j(2): i(1)}; show("map lit")
	_ = ps().sum(i(1), one(g())); show("ptr method")
	_ = vs().val(one(g())); show("val method")
	_ = is().sum(i(1), one(g())); show("iface method")
	_ = an().(I).sum(i(1), one(g())); show("assert method")
	_ = ps().next(one(g())).next(i(1)).sum(one(g()), j(1)); show("chain")
	_ = fn()(i(1), one(g())); show("func value")
	_ = gs()[one(g())]; show("index")
	_ = gs()[i(0):one(g())]; show("slice expr")
	_ = gm()[one(g())]; show("map index")
	_, ok = gm()[one(g())]; show("map index ok")
	gm()[i(1)] = one(g()); show("map store")
	gm()[one(g())] = i(1); show("map store key waits")
	gm()[one(g())] = one(g()); show("map store both")
	gm()[i(1)] += one(g()); show("map op")
	gs()[i(1)] = one(g()); show("elem store")
	gs()[one(g())] = i(1); show("elem store index waits")
	gs()[one(g())] = one(g()); show("elem store both")
	gs()[i(1)] += one(g()); show("elem op")
	gs()[one(g())] += i(1); show("elem op index waits")
	gs()[one(g())]++; show("elem inc")
	a[i(1)], a[j(2)] = one(g()), one(g()); show("pair store")
	a[i(1)], a[j(2)] = two(g()); show("pair from call")
	a[one(g())], a[j(2)] = i(1), j(2); show("pair index waits")
	*f(1), gm()[i(1)] = one(g()), j(1); show("deref and map")
	gm()[i(1)], *f(1) = j(1), one(g()); show("map and deref")
	ps().v, ps().arr[i(1)] = <-g(), <-g(); show("fields")
	ps().m[i(1)] = <-g(); show("field map")
	ps().arr[i(1)] = <-g(); show("field elem")
	mp[st()+"k"] = ps().next(one(g())); show("map of pointers")
	gc() <- one(g()); show("send")
	gc() <- i(1) + one(g()); show("send expr")
	_ = append(gs()[:i(1)], one(g()), j(1)); show("append")
	_ = copy(gs(), []int{one(g())}); show("copy")
	_ = vari(i(1), one(g()), j(1)); show("variadic")
	_ = min(i(1), one(g()), j(1)); show("min")
	_ = i(1) == 1 && b(g()) && j(1) == 1; show("and")
	_ = i(1) == 2 || b(g()) || j(1) == 1; show("or")
	_ = !b(g()) || i(1) == 1; show("not")
	if i(1) == one(g()) { log += "Y" }; show("if")
	if v := one(g()); v == i(1) { log += "Y" }; show("if init")
	switch i(1) { case one(g()): log += "C"; case j(2): log += "E" }; show("switch")
	switch one(g()) { case i(2), j(1): log += "C" }; show("switch tag waits")
	for k := i(0); k < one(g()); k += j(1) { log += "." }; show("for")
	for range gs()[:one(g())] { log += "." }; show("range")
	func() { defer add(i(1), one(g()), j(1)); log += "-" }(); show("defer")
	func() { defer ps().next(one(g())).sum(i(1), j(1)); log += "-" }(); show("defer method")
	_, _, _ = ret(); show("return")
	_, _ = retn(); show("named return")
	ifc = i(1) + one(g()); show("to interface")
	_ = fmt.Sprint(i(1), one(g()), st(), str(g())); show("sprint")
	_ = strings.Repeat(str(g()), i(1)) + st(); show("library arg")
	_ = float64(i(1))/float64(one(g())) + float64(j(1)); show("conversions")
	_ = []byte(st() + str(g())); show("bytes")
	var u, w = i(1), one(g()); show("var pair")
	u, w = one(g()), i(1); show("local pair")
	p := ps(); p.v, p = one(g()), ps(); show("p.v, p")
	_ = *f(one(g())) + i(1); show("deref arg")
	*f(one(g())) = i(1); show("deref target waits")
	*f(one(g())) = one(g()); show("deref both wait")
	*f(i(1)) = one(g()) + j(1); show("nested target")
	ps().next(1).v = one(g()); show("chain target")
	(*ps()).v = one(g()); show("paren target")
	ps().p, ok = &s, b(g()); show("ptr field, ok")
	fmt.Println(u, w, ok, ifc, p.v)
}
