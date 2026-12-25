package main

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
)

type H struct {
	a [2]int
	p *int
	n int
}
type D struct {
	h H
	g [2][2]int
}
type Row [2]int
type Pair[T any] struct{ x, y T }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

var calls int
var shared = [2]int{1, 2}

func f() [2]int       { calls++; return shared }
func ff() ([2]int, H) { return shared, H{a: shared, n: 7} }

// generic returns: each result must be a value of its own
func twice[T any](t T) (T, T)                  { return t, t }
func addr[T any](t T) (T, *T)                  { return t, &t }
func viaPtr[T any](t T) (T, *T)                { p := &t; return t, p }
func local[T any](t T) (T, T)                  { x := t; return x, t }
func getter[T any](t T) func() T               { return func() T { return t } }
func setter[T any](t T) (func() T, func(T))    { return func() T { return t }, func(v T) { t = v } }
func deferred[T any](t, u T) T                 { p := &t; defer func() { *p = u }(); return t }
func store[T any](m map[string]T, t T) T       { m["k"] = t; return t }
func send[T any](c chan T, t T) T              { c <- t; return t }
func app[T any](s []T, t T) ([]T, T)           { return append(s, t), t }
func appKeep[T any](s []T, t T) ([]T, T)       { s = append(s, t); return s, t }
func pairOf[T any](t T) Pair[T]                { return Pair[T]{t, t} }
func pairAnd[T any](t T) (Pair[T], T)          { return Pair[T]{t, t}, t }
func sliceOf[T any](t T) []T                   { return []T{t, t, t} }
func arrOf[T any](t T) [2]T                    { return [2]T{t, t} }
func mapOf[T any](t T) map[int]T               { return map[int]T{1: t, 2: t} }
func anys[T any](t T) (any, any)               { return t, t }
func anyAnd[T any](t T) (any, T)               { return t, t }
func iface[T any](t T) any                     { return t }
func named[T any](t T) (r, q T)                { r, q = t, t; return }
func namedBare[T any](t T) (r T, g func() T)   { r = t; g = func() T { return r }; return }
func field[T any](p *Pair[T]) (T, T)           { return p.x, p.x }
func fieldOne[T any](p *Pair[T]) T             { return p.x }
func fromLocalStruct[T any](t T) (T, Pair[T])  { q := Pair[T]{t, t}; return q.x, q }
func elem[T any](s []T) T                      { return s[0] }
func elemLocal[T any](s []T) T                 { v := s[0]; return v }
func rangeLast[T any](s []T) (l T)             { for _, v := range s { l = v }; return l }
func rangeRet[T any](s []T) T                  { for _, v := range s { return v }; panic(0) }
func deref[T any](p *T) T                      { return *p }
func derefTwo[T any](p *T) (T, T)              { v := *p; return v, *p }
func call[T any](t T, g func(T)) T             { g(t); return t }
func calls2[T any](t T) (T, T)                 { g := func() T { return t }; return g(), g() }
func mapFn[T any](s []T, g func(T) T) []T      { var r []T; for _, v := range s { r = append(r, g(v)) }; return r }
func ident[T any](t T) T                       { return t }
func variadic[T any](ts ...T) (T, []T)         { return ts[0], ts }
func swap[T any](a, b T) (T, T)                { return b, a }
func global[T any](t T, keep *[]T) T           { *keep = append(*keep, t); return t }
func loopRet[T any](t T, n int) (r []T)        { for i := 0; i < n; i++ { r = append(r, ident(t)) }; return }
func cond[T any](b bool, t T) (T, T)           { if b { return t, t }; return ident(t), t }
func seq[T any](t T) func(func(T) bool)        { return func(y func(T) bool) { for i := 0; i < 2; i++ { if !y(t) { return } } } }
func constr[T ~[2]int](t T) (T, func())        { return t, func() { t[0] = 99 } }
func constrDefer[T ~[2]int](t T) T             { defer func() { t[0] = 99 }(); return t }

type Box[T any] struct{ v T }

func (b *Box[T]) Get() T         { return b.v }
func (b Box[T]) Val() T          { return b.v }
func (b *Box[T]) Swap(n T) (o T) { o = b.v; b.v = n; return }
func (b *Box[T]) Two() (T, T)    { return b.v, b.v }

func gen() {
	A := func() [2]int { return [2]int{1, 2} }
	show := func(xs ...any) string { return fmt.Sprint(xs...) }
	try("g twice", func() string { x, y := twice(A()); x[0] = 9; return show(x, y) })
	try("g twice2", func() string { x, y := twice(A()); y[0] = 9; return show(x, y) })
	try("g addr", func() string { x, p := addr(A()); x[0] = 9; r := show(x, *p); p[1] = 8; return r + show(x, *p) })
	try("g viaPtr", func() string { x, p := viaPtr(A()); x[0] = 9; r := show(x, *p); p[1] = 8; return r + show(x, *p) })
	try("g local", func() string { x, y := local(A()); x[0] = 9; return show(x, y) })
	try("g getter", func() string { g := getter(A()); x := g(); x[0] = 9; y := g(); y[1] = 8; return show(x, y, g()) })
	try("g setter", func() string { g, s := setter(A()); x := g(); s([2]int{5, 5}); y := g(); x[0] = 9; return show(x, y, g()) })
	try("g deferred", func() string { return show(deferred(A(), [2]int{7, 7})) })
	try("g store", func() string { m := map[string][2]int{}; x := store(m, A()); x[0] = 9; return show(x, m) })
	try("g send", func() string { c := make(chan [2]int, 1); x := send(c, A()); x[0] = 9; return show(x, <-c) })
	try("g app", func() string { s, x := app(nil, A()); x[0] = 9; s[0][1] = 8; return show(s, x) })
	try("g app room", func() string { s, x := app(make([][2]int, 0, 4), A()); x[0] = 9; s[0][1] = 8; return show(s, x) })
	try("g appKeep", func() string { s, x := appKeep(nil, A()); x[0] = 9; s[0][1] = 8; return show(s, x) })
	try("g pairOf", func() string { p := pairOf(A()); p.x[0] = 9; return show(p) })
	try("g pairAnd", func() string { p, x := pairAnd(A()); p.x[0] = 9; x[1] = 8; return show(p, x) })
	try("g sliceOf", func() string { s := sliceOf(A()); s[0][0] = 9; s[2][1] = 8; return show(s) })
	try("g arrOf", func() string { s := arrOf(A()); s[0][0] = 9; return show(s) })
	try("g mapOf", func() string { m := mapOf(A()); x := m[1]; x[0] = 9; return show(m, x) })
	try("g anys", func() string { a, b := anys(A()); x := a.([2]int); x[0] = 9; return show(a, b, x) })
	try("g anyAnd", func() string { a, x := anyAnd(A()); x[0] = 9; return show(a, x) })
	try("g iface", func() string { v := A(); a := iface(v); v[0] = 9; return show(a, v) })
	try("g named", func() string { x, y := named(A()); x[0] = 9; return show(x, y) })
	try("g namedBare", func() string { x, g := namedBare(A()); x[0] = 9; return show(x, g()) })
	try("g field", func() string { p := &Pair[[2]int]{A(), A()}; x, y := field(p); x[0] = 9; y[1] = 8; return show(x, y, *p) })
	try("g fieldOne", func() string { p := &Pair[[2]int]{A(), A()}; x := fieldOne(p); x[0] = 9; return show(x, *p) })
	try("g fromLocalStruct", func() string { x, q := fromLocalStruct(A()); x[0] = 9; return show(x, q) })
	try("g elem", func() string { s := [][2]int{A()}; x := elem(s); x[0] = 9; return show(x, s) })
	try("g elemLocal", func() string { s := [][2]int{A()}; x := elemLocal(s); x[0] = 9; return show(x, s) })
	try("g rangeLast", func() string { s := [][2]int{A(), A()}; x := rangeLast(s); x[0] = 9; return show(x, s) })
	try("g rangeRet", func() string { s := [][2]int{A(), A()}; x := rangeRet(s); x[0] = 9; return show(x, s) })
	try("g deref", func() string { v := A(); x := deref(&v); x[0] = 9; return show(x, v) })
	try("g derefTwo", func() string { v := A(); x, y := derefTwo(&v); x[0] = 9; y[1] = 8; return show(x, y, v) })
	try("g call", func() string { var k [2]int; x := call(A(), func(v [2]int) { k = v; k[1] = 7 }); x[0] = 9; return show(x, k) })
	try("g calls2", func() string { x, y := calls2(A()); x[0] = 9; return show(x, y) })
	try("g mapFn", func() string { s := [][2]int{A(), A()}; r := mapFn(s, ident[[2]int]); r[0][0] = 9; return show(s, r) })
	try("g variadic", func() string { x, s := variadic(A(), A()); x[0] = 9; return show(x, s) })
	try("g swap", func() string { a, b := A(), [2]int{3, 4}; a, b = swap(a, b); a[0] = 9; return show(a, b) })
	try("g global", func() string { var k [][2]int; x := global(A(), &k); x[0] = 9; return show(x, k) })
	try("g loopRet", func() string { r := loopRet(A(), 3); r[0][0] = 9; return show(r) })
	try("g cond", func() string { a, b := cond(true, A()); c, d := cond(false, A()); a[0], c[0] = 9, 9; return show(a, b, c, d) })
	try("g seq", func() string { var k [][2]int; for v := range seq(A()) { v[0]++; k = append(k, v) }; return show(k) })
	try("g constr", func() string { x, set := constr(A()); set(); return show(x) })
	try("g constrDefer", func() string { return show(constrDefer(A())) })
	try("g box", func() string { b := &Box[[2]int]{A()}; x := b.Get(); x[0] = 9; y := b.Val(); y[1] = 8; o := b.Swap([2]int{5, 5}); o[0] = 6; p, q := b.Two(); p[0] = 4; return show(x, y, o, p, q, b.v) })
	try("g twice struct", func() string { x, y := twice(H{a: A()}); x.a[0] = 9; return show(x.a, y.a) })
	try("g getter struct", func() string { g := getter(H{a: A()}); x := g(); x.a[0] = 9; return show(x.a, g().a) })
	try("g twice named", func() string { x, y := twice(Row{1, 2}); x[0] = 9; return show(x, y) })
	try("g twice nested", func() string { x, y := twice([2][2]int{{1, 2}, {3, 4}}); x[0][0] = 9; return show(x, y) })
}

func hs(s []H) string {
	r := ""
	for _, h := range s {
		r += fmt.Sprint(h.a, h.p != nil, h.n, " ")
	}
	return r
}

func plain() {
	mk := func(n int) [][2]int { s := make([][2]int, n, n+3); for i := range s { s[i] = [2]int{i, i * 10} }; return s }
	mh := func(n int) []H { s := make([]H, n, n+3); for i := range s { k := i; s[i] = H{[2]int{i, i * 10}, &k, i} }; return s }
	try("tuple of calls", func() string { a, b := f(), f(); a[0] = 9; return fmt.Sprint(a, b, shared, calls) })
	try("tuple call", func() string { a, h := ff(); a[0] = 9; h.a[1] = 8; return fmt.Sprint(a, h.a, shared) })
	try("swap vars", func() string { a, b := [2]int{1, 2}, [2]int{3, 4}; pa := &a; a, b = b, a; a[0] = 9; return fmt.Sprint(a, b, *pa) })
	try("swap elems", func() string { s := mk(3); p, v := &s[0], s[2][:]; s[0], s[2] = s[2], s[0]; p[1] = 7; v[1] = 6; return fmt.Sprint(s, *p, v) })
	try("rotate", func() string { s := mk(4); s[0], s[1], s[2] = s[1], s[2], s[0]; s[0][0] = 99; return fmt.Sprint(s) })
	try("append self grow", func() string { s := mk(3)[:3:3]; t := append(s, s...); t[0][0] = 99; t[4][1] = 88; return fmt.Sprint(s, t) })
	try("append self room", func() string { s := mk(3); t := append(s, s...); t[0][0] = 99; t[4][1] = 88; return fmt.Sprint(s, t) })
	try("append forward overlap", func() string { s := mk(5); t := append(s[:2], s[1:4]...); return fmt.Sprint(s, t) })
	try("append delete", func() string { s := mk(5); p := &s[1]; t := append(s[:1], s[2:]...); p[0] = 77; return fmt.Sprint(s, t, *p) })
	try("append insert", func() string { s := mk(4); s = append(s[:2], s[1:]...); s[1] = [2]int{5, 5}; return fmt.Sprint(s) })
	try("append from later one", func() string { s := mk(4); t := append(s[:1], s[3]); t[1][0] = 66; return fmt.Sprint(s, t) })
	try("append own elem", func() string { s := mk(4); t := append(s[:1], s[1], s[0]); return fmt.Sprint(s, t) })
	try("append swapped elems", func() string { s := mk(4); t := append(s[:0], s[1], s[0], s[3], s[2]); return fmt.Sprint(s, t) })
	try("append keeps view", func() string { s := mk(4); v := s[1][:]; t := append(s[:1], [2]int{5, 6}); return fmt.Sprint(v, t) })
	try("append var twice", func() string { s := make([][2]int, 0, 4); x := [2]int{1, 2}; s = append(s, x, x); x[0] = 9; s[0][1] = 8; return fmt.Sprint(s, x) })
	try("append spare written", func() string { s := mk(4); b := s[:2]; x := [2]int{7, 7}; b = append(b, x); x[0] = 0; return fmt.Sprint(s, b) })
	try("copy up", func() string { s := mk(5); n := copy(s[1:], s); s[0][0] = 99; return fmt.Sprint(n, s) })
	try("copy down", func() string { s := mk(5); n := copy(s, s[1:]); s[4][0] = 99; return fmt.Sprint(n, s) })
	try("copy same", func() string { s := mk(3); copy(s, s); return fmt.Sprint(s) })
	try("H append self", func() string { s := mh(2); t := append(s, s...); t[2].a[0] = 99; *t[2].p = 55; return hs(s) + hs(t) + fmt.Sprint(*s[0].p) })
	try("H delete", func() string { s := mh(4); p := &s[1]; q := &s[1].a; t := append(s[:1], s[2:]...); p.n = 77; q[0] = 78; return hs(s) + hs(t) })
	try("H copy up", func() string { s := mh(4); copy(s[1:], s); s[0].a[0] = 99; s[0].p = nil; return hs(s) })
	try("H insert", func() string { s := mh(3); s = append(s[:1], append([]H{{n: 42}}, s[1:]...)...); return hs(s) })
	try("H clear", func() string { s := mh(3); v := s[1].a[:]; p := &s[2]; clear(s); v[0] = 5; p.n = 6; return hs(s) })
	try("H slices", func() string { s := mh(4); s = slices.Insert(s, 1, H{n: 9}); s = slices.Delete(s, 2, 3); slices.Reverse(s); return hs(s) + hs(slices.Clone(s)) })
	try("slices rotate", func() string { s := mk(4); s = slices.Insert(s, 1, s[2], s[3]); s = slices.Replace(s, 0, 2, [2]int{1, 1}); s = slices.Compact(s); return fmt.Sprint(s, slices.Repeat(s[:1], 2), slices.Concat(s[:1], s[:1])) })
	try("D nested", func() string { d := []D{{g: [2][2]int{{1, 2}, {3, 4}}}, {}}; v := d[1].g[0][:]; d[0], d[1] = d[1], d[0]; d[1].g[0][0] = 9; d = append(d[:1], d...); return fmt.Sprint(v, d[0].g, d[1].g, d[2].g) })
	try("sort.Slice", func() string { s := mk(5); p := &s[0]; v := s[4][:]; sort.Slice(s, func(i, j int) bool { return s[i][0] > s[j][0] }); p[1] = 7; return fmt.Sprint(s, *p, v) })
	try("sort.Slice big", func() string { s := make([]H, 200); for i := range s { s[i] = H{a: [2]int{(i * 7919) % 200, i}, n: (i * 7919) % 200} }; sort.Slice(s, func(i, j int) bool { return s[i].n < s[j].n }); ok := true; for i := range s { ok = ok && s[i].n == i && s[i].a[0] == i }; s[0].a[0] = -1; return fmt.Sprint(ok, s[1].a[0]) })
	try("sort.SliceStable", func() string { s := mh(6); sort.SliceStable(s, func(i, j int) bool { return s[i].n%2 < s[j].n%2 }); s[0].a[0] = 50; return hs(s) })
	try("Swapper same", func() string { s := mk(2); w := reflect.Swapper(s); w(1, 1); w(0, 1); return fmt.Sprint(s) })
	try("Swapper range", func() string { s := mk(2); reflect.Swapper(s[:1:3])(0, 1); return "no panic" })
	try("reflect clear", func() string { s := mk(3); v := s[1][:]; reflect.ValueOf(s[:2]).Clear(); s[0][0] = 4; return fmt.Sprint(s, v) })
	try("reflect clear named", func() string { type L []Row; s := L{{1, 2}, {3, 4}}; reflect.ValueOf(s).Clear(); s[0][0] = 4; return fmt.Sprint(s) })
	try("reflect append", func() string { s := mk(2); r := reflect.Append(reflect.ValueOf(s), reflect.ValueOf(s[0])).Interface().([][2]int); r[2][0] = 9; return fmt.Sprint(s, r) })
	try("nested map", func() string { m := []map[int][2]int{{}}; x := [2]int{1, 2}; m[0][1] = x; x[0] = 9; mm := map[int]map[int]H{1: {}}; h := H{a: x}; mm[1][2] = h; h.a[1] = 8; return fmt.Sprint(m, mm[1][2].a, h.a) })
	try("map elem out", func() string { m := map[int][2]int{1: {1, 2}}; x := m[1]; x[0] = 9; y, ok := m[1]; y[1] = 8; return fmt.Sprint(m, x, y, ok) })
	try("panic value", func() (r string) { x := [2]int{1, 2}; defer func() { v := recover(); x[0] = 9; r = fmt.Sprint(v, x) }(); panic(x) })
	try("clear part", func() string { s := mk(4); clear(s[1:3]); s[1][0] = 5; return fmt.Sprint(s) })
	try("rows of rows", func() string { s := [][2][2]int{{{1, 2}, {3, 4}}, {{5, 6}, {7, 8}}}; r := &s[0][1]; s = append(s[:0], s[1]); r[0] = 99; return fmt.Sprint(s, *r, s[:2]) })
}

func main() { plain(); gen() }
