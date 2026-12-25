package main

import (
	"fmt"
	"strings"
	"sync"
)

var log []string
var wg sync.WaitGroup

func w(s string, n int)     { log = append(log, fmt.Sprint(s, n)) }
func i(n int) int           { w("i", n); return n }
func pair(a int) (int, int) { w("pair", a); return a, a + 1 }
func vs(xs ...int) int      { w("vs", len(xs)); return len(xs) }
func ch(n int) chan int     { w("ch", n); c := make(chan int, 1); c <- n; return c }

type S struct{ n int }
type AS struct{ a [2]int }
type E struct{ S }
type Sn interface{ show(n int) }
type G[T any] struct{ v T }

func mk(n int) S         { w("mk", n); return S{n} }
func pmk(n int) *S       { w("pmk", n); return &S{n} }
func amk(n int) AS       { w("amk", n); return AS{[2]int{n, n}} }
func emk(n int) E        { w("emk", n); return E{S{n}} }
func imk(n int) Sn       { w("imk", n); return S{n} }
func gmk(n int) G[int]   { w("gmk", n); return G[int]{n} }
func fn(n int) func(int) { w("fn", n); return func(k int) { w("fnrun", n*10+k) } }

func (s S) show(n int)     { w("show", s.n*10+n) }
func (s S) two(a, b int)   { w("two", s.n*100+a*10+b) }
func (s S) var_(xs ...int) { w("var", s.n*10+len(xs)) }
func (s S) ret(n int) int  { w("ret", s.n*10+n); return n }
func (s S) self(n int) S   { w("self", n); return S{s.n + n} }
func (s *S) pshow(n int)   { w("pshow", s.n*10+n) }
func (a AS) show(n int)    { w("ashow", a.a[0]*10+n) }
func (g G[T]) show(n int)  { w("gshow", n) }

func do(name string, f func()) {
	log = nil
	f()
	wg.Wait()
	fmt.Println(name, strings.Join(log, " "))
}

var ss = []S{{1}, {2}, {3}}
var ms = map[string]S{"a": {4}}

func main() {
	s, ps, as := S{5}, &S{6}, AS{[2]int{7, 7}}
	do("1", func() { defer mk(1).show(vs(pair(i(2)))) })
	do("2", func() { defer mk(1).two(i(3), vs(pair(i(2)))) })
	do("3", func() { defer S{i(1)}.show(vs(pair(i(2)))) })
	do("5", func() { defer pmk(1).pshow(vs(pair(i(2)))) })
	do("6", func() { defer mk(1).two(pair(i(2))) })
	do("7", func() { defer fn(1)(vs(pair(i(2)))) })
	do("8", func() { mk(1).show(vs(pair(i(2)))) })
	do("9", func() { defer pmk(1).show(vs(pair(i(2)))) })
	do("10", func() { defer mk(1).self(i(3)).show(vs(pair(i(2)))) })
	do("11", func() { defer ss[i(1)].show(vs(pair(i(2)))) })
	do("12", func() { defer (*pmk(1)).show(vs(pair(i(2)))) })
	do("13", func() { defer emk(1).show(vs(pair(i(2)))) })
	do("14", func() { defer imk(1).show(vs(pair(i(2)))) })
	do("15", func() { defer amk(1).show(vs(pair(i(2)))) })
	do("16", func() { defer gmk(1).show(vs(pair(i(2)))) })
	do("17", func() { defer mk(1).var_(vs(pair(i(2))), i(4), vs(pair(i(5)))) })
	do("18", func() { defer mk(1).ret(vs(pair(i(2)))) })
	do("19", func() { defer mk(vs(pair(i(1)))).show(vs(pair(i(2)))) })
	do("20", func() { defer mk(vs(pair(i(1)))).show(i(2)) })
	do("21", func() { defer s.show(vs(pair(i(2)))) })
	do("22", func() { defer ps.show(vs(pair(i(2)))); ps = &S{8} })
	do("23", func() { defer as.show(vs(pair(i(2)))); as.a[0] = 9 })
	do("24", func() { defer ms["a"].show(vs(pair(i(2)))) })
	do("25", func() { defer S{<-ch(3)}.show(vs(pair(i(2)))) })
	do("26", func() { defer emk(1).S.show(vs(pair(i(2)))) })
	do("27", func() { defer mk(1).show(i(6) + vs(pair(i(2)))) })
	do("28", func() { defer mk(1).show(i(6)) })
	do("29", func() { defer S.show(mk(1), vs(pair(i(2)))) })
	do("30", func() { defer mk(i(7)).two(vs(pair(i(3))), vs(pair(i(2)))) })
	do("31", func() { defer S{ps.n}.show(vs(pair(i(2)))) })
	do("32", func() { defer mk(1).show(vs(pair(vs(pair(i(2)))))) })
	do("g1", func() { c := make(chan int); go gs{1, c}.mk(1).run(vs(pair(i(2)))); <-c })
	do("g2", func() { c := make(chan int); go gmkc(1, c).run(vs(pair(i(2)))); <-c })
	do("g3", func() { c := make(chan int); go gs{i(1), c}.run(vs(pair(i(2)))); <-c })
	do("g4", func() { c := make(chan int); go gmkc(1, c).run2(i(3), vs(pair(i(2)))); <-c })
	do("g5", func() { c := make(chan int); go pgmkc(1, c).run(vs(pair(i(2)))); <-c })
	do("loop", func() {
		for k := range 2 {
			defer mk(k).show(vs(pair(i(k + 5))))
		}
	})
	do("panic", func() {
		defer func() { w(fmt.Sprint(recover()), 0) }()
		defer pan(1).show(vs(pair(i(2))))
	})
	do("cap", func() {
		x := 1
		defer mk(x).show(vs(pair(func() int { x++; return x }())))
		x = 50
	})
	do("lit", func() {
		x := 3
		defer mk(x).two(vs(pair(i(2))), func() int { return x }())
		x = 50
	})
	do("cond", func() {
		if x := i(1); x > 0 {
			defer mk(x).show(vs(pair(i(2))))
		}
	})
	// form 2
	m, a := map[string]int{}, []int{0, 0, 0}
	var x int
	st := func(n int) []byte { w("st", n); return []byte("zz") }
	str := func(n int) string { w("str", n); return "k" }
	do("m1", func() { x, m[string(append([]byte("q"), st(1)[:0]...))] = pair(vs(pair(i(2)))) })
	do("m2", func() { x, m[str(1)] = pair(vs(pair(i(2)))) })
	do("m3", func() { x, m[string(append(st(3), st(1)[:0]...))] = pair(vs(pair(i(2)))) })
	do("m4", func() { x, a[len(append([]int{}, a[:i(1)]...))] = pair(vs(pair(i(2)))) })
	do("m5", func() { m[string(append([]byte("q"), st(1)[:0]...))] = vs(pair(i(2))) })
	do("m6", func() { m[string(append([]byte("q"), st(1)[:0]...))], x = i(4), vs(pair(i(2))) })
	do("m7", func() {
		x, m[strings.Join(append([]string{"q"}, strings.Split(str(1), "")...), "")] = pair(vs(pair(i(2))))
	})
	do("m8", func() { x, m[string(st(1))] = pair(vs(pair(i(2)))) })
	do("m9", func() { x, m[string(append([]byte("q"), st(1)[:0]...))] = pair(i(2)) })
	fmt.Println(len(m), a, x)
}

type gs struct {
	n int
	c chan int
}

func gmkc(n int, c chan int) gs   { w("gmkc", n); return gs{n, c} }
func pgmkc(n int, c chan int) *gs { w("pgmkc", n); return &gs{n, c} }
func (g gs) mk(n int) gs          { w("gsmk", n); return g }
func (g gs) run(n int)            { w("run", g.n*10+n); g.c <- 1 }
func (g gs) run2(a, b int)        { w("run2", g.n*100+a*10+b); g.c <- 1 }
func pan(n int) S                 { w("pan", n); panic("pan") }
