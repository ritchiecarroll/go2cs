// A defined type over another package's alias of a func or struct literal, `type D1 lib.F1` over `type F1 = func(far.T, *far.T)
// (sum int, err error)`, declares what the literal declares. No syntax of this package spells the literal: the converter writes it
// from the type (aliasTargetLiteral.go). The types come from packages this one imports, from one it does not, and from its own.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"DefinedOverForeignLiteralAlias/far"
	"DefinedOverForeignLiteralAlias/lib"
	"DefinedOverForeignLiteralAlias/mid"
)

type D0 lib.F0
type D1 lib.F1
type D2 lib.F2
type D3 lib.F3
type D4 lib.F4
type D5 lib.F5
type D6 lib.F6
type E0 lib.S0
type E1 lib.S1
type E2 lib.S2
type E3 lib.S3
type E4 lib.S4
type H1 lib.G1[string]
type H2 lib.G2[int, []string]
type HT[T any] lib.G2[string, T]
type HF[T any] lib.G1[T]
type Sf lib.Self
type via = lib.S1
type D7 lib.F7
type E5 lib.S5
type getter int

func (g getter) Get() int { return int(g) }

type overVia via
type Emb struct {
	E1
	mid.MB
	F D2
}
type OverMid mid.MS

func (d D0) Run()           { d() }
func (d D2) Len() int       { return len(d("x")) }
func (e *E1) Bump()         { e.A++; e.C = append(e.C, e.C...) }
func (e E2) Get() string    { return e.Hello() }
func (h HT[T]) Value() T    { return h.Val }
func (f HF[T]) Apply(x T) T { return f(x, nil) }
func (o overVia) Sum() int  { return o.A + o.B }

type runner interface{ Run() }

func main() {
	n := 0
	D0(func() { n++ }).Run()
	var r runner = D0(func() { n += 10 })
	r.Run()
	s1 := lib.Make()
	t := s1.C[0]
	d1 := D1(nil)
	fmt.Println(n, d1 == nil, reflect.TypeOf(d1))
	e1 := E1(s1)
	e1.Bump()
	fmt.Println(e1.A, len(e1.C), lib.Take(lib.S1(e1)), lib.Take(s1), t.Twice())
	j, _ := json.Marshal(e1)
	fmt.Println(string(j))
	f, _ := reflect.TypeOf(e1).FieldByName("C")
	fmt.Println(f.Tag.Get("json"), f.Tag.Get("xml"), reflect.TypeOf(e1), reflect.TypeOf(e1).Kind(), reflect.TypeOf(e1).NumField())
	e2 := E2{Base: lib.Base{ID: 4}, Writer: os.Stdout, N: 5}
	e2.T = &t
	e2.Inc()
	fmt.Println(e2.Get(), e2.ID, e2.V, e2.Twice(), e2.N)
	fmt.Fprintln(e2, "written")
	var e3 E3
	e3.In.X = 7
	e3.Arr[1].Z = "z"
	e3.P = &struct{ Q int }{8}
	e3.Fn = func(w struct{ W int }) int { return w.W }
	fmt.Println(e3.In, e3.Arr, e3.P.Q, e3.Fn(struct{ W int }{9}), lib.Take3(lib.S3(e3)))
	e4 := E4{Du: 1500, G: [4]byte{1, 2}}
	e4.A, e4.B = 1, "b"
	fmt.Printf("%v %+v\n", e4.Pair, e4)
	fmt.Println(H1(func(a string, b []string) string { return a + "!" })("h", nil))
	h2 := H2{Key: 1, Val: []string{"v"}, M: map[int][]string{2: {"w"}}}
	fmt.Println(h2, HT[bool]{Val: true}.Value(), HF[int](func(a int, _ []int) int { return a + 1 }).Apply(4))
	fmt.Println(overVia{A: 1, B: 2}.Sum(), OverMid{A: 3}.A, E0{} == E0{}, Sf{Next: &lib.Node{V: 6}}.Next.V)
	m := mid.New()
	m.Add(5)
	fmt.Println(m.A, m.C[0].V, len(mid.MG{Key: "k"}.M), mid.MB{N: 2}.Own())

	em := Emb{E1: e1, MB: mid.MB{Base: lib.Base{ID: 1}, N: 3}}
	em.Bump()
	fmt.Println(em.A, em.Own(), em.ID, em.Hello(), em.F == nil)
	d6 := D6(func(a, b int, _ string) (x, y int) { return b, a })
	x, y := d6(1, 2, "")
	fmt.Println(x, y, D5(nil) == nil, D4(nil) == nil, D3(func(f func(int) string, _ map[string][]far.Pair[int, string]) [2]int { return [2]int{len(f(1))} })(func(int) string { return "abc" }, nil))
	d7 := D7(func(g interface{ Get() int }, r int) interface{} { return g.Get() + r })
	e5 := E5{V: getter(3), Writer: os.Stderr}
	fmt.Println(d7(getter(4), 3), e5.V.Get(), e5.Writer == os.Stderr, lib.Get(lib.S5(e5)))
	type local lib.S1
	type localF lib.F6
	l := local{A: 9}
	p, q := localF(d6)(3, 4, "")
	fmt.Println(l.A, p, q, fmt.Sprintf("%T", l))
	switch v := any(e1).(type) {
	case lib.S1:
		fmt.Println("lib", v.A)
	case mid.MS:
		fmt.Println("mid", v.A)
	case E1:
		fmt.Println("E1", v.A)
	}
}
