package main

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
)

func mk[S ~[]E, E any](n, c int) S { return make(S, n, c) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			_, re := r.(runtime.Error)
			fmt.Println(name, "PANIC", r, re)
		}
	}()
	f()
}

var g int

func bump() int           { g++; return g }
func pick(a, b int) int   { return a*100 + b }

var pkgx = pick(g, bump())

func two() (int, int) { return 7, 8 }

type counter struct{ n int }

func (c counter) Get() int { return c.n }
func (c *counter) Inc()    { c.n++ }

type lexer struct{}
type stateFn func(*lexer) stateFn

func lexStart(*lexer) stateFn { return nil }

type ping func(*lexer) pong
type pong func(*lexer) ping

func pingStart(*lexer) pong { return nil }

func trace(s string, v int) int { fmt.Print(s, " "); return v }
func h() int                    { return trace("h", 3) }
func g1() (int, int)            { trace("g", 0); return 1, 2 }
func g2() (int, int)            { trace("g2", 0); return 3, 4 }
func ff(a, b int) int           { return trace("f", a+b) }
func ok() bool                  { trace("ok", 0); return true }
func spread() (bool, int)       { return h() == ff(g1()) && ok(), ff(g2()) }
func spreadWk() (bool, int)     { v := h() == ff(g1()) && ok(); return v, ff(g2()) }

var saved func() int

func store(f func() int) int { saved = f; return 0 }

type C struct{ n int }

type M interface{ M() string }
type TT struct{ a int }

func (t TT) M() string { return fmt.Sprint("M", t.a) }

func callM(m M) string { return m.M() }

func shared[T any]() any { type fixed struct{ N int }; return fixed{1} }
func sharedWk[T any]() any {
	type fixed struct {
		N int
		_ [0]T
	}
	return fixed{N: 1}
}
func half[T, U any]() any { type half struct{ N U }; var u U; return half{u} }

func next() int { return 0 }
func cdiv[T ~complex128](xs []T, b T) { xs[next()] /= b }
func cdivWk[T ~complex128](xs []T, b T) { k := next(); xs[k] /= b }

func anonA() any { return struct{ X, Y int }{1, 2} }
func anonB() any { return struct{ X, Y int }{1, 2} }
func anonP() any { return &struct{ X int }{1} }

func main() {
	try("mk5-1", func() { s := mk[[]int](5, -1); fmt.Println("mk", len(s), cap(s)) })
	try("mk5-2", func() { s := mk[[]int](5, -2); fmt.Println("mk", len(s), cap(s)) })
	n1 := -1
	try("mklit", func() { s := make([]int, 5, n1); fmt.Println("mk", len(s), cap(s)) })
	{
		var x []int64
		x = append(x, 1)
		fmt.Println("cap", cap(x))
	}
	fmt.Println("pkgx", pkgx)
	g = 0
	switch 101 {
	case pick(g, bump()):
		fmt.Println("case go order")
	default:
		fmt.Println("case other order")
	}
	g = 1
	switch pick(g, bump()) {
	case 202:
		fmt.Println("tag go order")
	default:
		fmt.Println("tag other")
	}
	g = 0
	{
		b := bump()
		fmt.Println("wk", pick(g, b))
	}
	zero := 0
	try("div", func() { fmt.Println(4/zero, bump()) })
	fmt.Println("g after div", g)
	{
		x := []int{1, 2, 3}
		k := 3
		try("ma1", func() { x[1], x[k] = 4, 5 })
		fmt.Println(x)
		v := 0
		try("ma2", func() { v, x[k] = two() })
		fmt.Println(v)
		n := 1
		try("ma3", func() { n2, v2 := 2, x[k]; _, _ = n2, v2 })
		func() {
			defer func() { recover(); fmt.Println("n", n) }()
			n, v := 2, x[k+6]
			_, _ = n, v
		}()
		func() {
			var n int
			defer func() { recover(); fmt.Println("n redeclared", n) }()
			n, v := 2, x[k+6]
			_, _ = n, v
		}()
		type P struct{ x int }
		var p *P
		total := 0
		try("ma4", func() { total, p.x = 9, 1 })
		fmt.Println(total)
		var m map[string]int
		total = 0
		try("ma5", func() { total, m["a"] = 9, 1 })
		fmt.Println(total)
	}
	{
		c := counter{1}
		var f1, ok1 = any(c.Get).(func() int)
		f2, ok2 := any(c.Get).(func() int)
		c.Inc()
		fmt.Println("varok", f1(), ok1, f2(), ok2)
	}
	{
		st := lexStart
		fmt.Printf("%T\n", st)
		switch any(st).(type) {
		case stateFn:
			fmt.Println("stateFn")
		case func(*lexer) stateFn:
			fmt.Println("func")
		}
		pp := pingStart
		fmt.Printf("%T\n", pp)
		var st2 func(*lexer) stateFn = lexStart
		var pp2 func(*lexer) pong = pingStart
		fmt.Printf("wk %T %T\n", st2, pp2)
	}
	{
		a, b := spread()
		fmt.Println(a, b)
		a, b = spreadWk()
		fmt.Println("wk", a, b)
	}
	{
		o := counter{4}
		xs := []int{0}
		xs[store(o.Get)]++
		o.n = 9
		fmt.Println("incr", saved(), xs)
		o.n = 4
		xs[store(o.Get)] += 1
		o.n = 9
		fmt.Println("plus=", saved(), xs)
		o.n = 4
		i := store(o.Get)
		xs[i]++
		o.n = 9
		fmt.Println("wk", saved(), xs)
	}
	{
		i := 1
		switch v := func() any { i = 2; return C{i} }().(type) {
		case C:
			fmt.Println("guard", v.n, i)
		}
		i = 1
		x := func() any { i = 2; return C{i} }()
		switch v := x.(type) {
		case C:
			fmt.Println("wk", v.n, i)
		}
	}
	{
		var p *TT
		try("nilM", func() { var s M = p; s.M() })
		try("nilM2", func() { callM(p) })
	}
	fmt.Println("shared", reflect.TypeOf(shared[int]()) == reflect.TypeOf(shared[string]()))
	fmt.Printf("%T %T\n", shared[int](), half[int, string]())
	fmt.Println("shared wk", reflect.TypeOf(sharedWk[int]()) == reflect.TypeOf(sharedWk[string]()))
	fmt.Printf("%T\n", sharedWk[int]())
	{
		xs := []complex128{1}
		cdiv(xs, 0)
		fmt.Println(xs)
		xs = []complex128{1}
		cdivWk(xs, 0)
		fmt.Println("wk", xs)
		xs = []complex128{6 + 2i}
		cdiv(xs, 2)
		fmt.Println(xs)
	}
	{
		var s1 float32 = 0.1 * (1 << 3) * 0.3
		var s2 float32 = 0.1 * 8 * 0.3
		fmt.Println("f32", s1, s2, float32(1+1.0/(1<<24)+1.0/(1<<60)))
	}
	{
		fmt.Println("anon", anonA() == anonB(), reflect.TypeOf(anonA()) == reflect.TypeOf(anonB()), reflect.DeepEqual(anonA(), anonB()))
		m := map[any]int{anonA(): 1}
		m[anonB()]++
		fmt.Println(len(m))
		v, ok := anonA().(struct{ X, Y int })
		fmt.Println(v, ok)
		_, ok = anonP().(*struct{ X int })
		fmt.Println(ok)
	}
	{
		c := counter{1}
		f1 := c.Get
		f2 := c.Get
		fmt.Println("ptrs", reflect.ValueOf(f1).Pointer() == reflect.ValueOf(f2).Pointer())
	}
	_ = errors.New
}
