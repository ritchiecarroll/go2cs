package main

import "fmt"

type H struct {
	a [2]int
	n int
}
type Row [2]int
type Box[T any] struct{ v T }

func (b *Box[T]) Get() T      { return b.v }
func (b Box[T]) Val() T       { return b.v }
func (b *Box[T]) Two() (T, T) { return b.v, b.v }
func (b *Box[T]) Swap(n T) T  { o := b.v; b.v = n; return o }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

func gNamed[T any](t T) (r T, g func() T)      { r = t; g = func() T { return r }; return }
func gNamedExpl[T any](t T) (r T, g func() T)  { r = t; g = func() T { return r }; return r, g }
func gLocalCap[T any](t T) (T, func() T)       { r := t; g := func() T { return r }; return r, g }
func gLocalPtr[T any](t T) (T, *T)             { r := t; p := &r; return r, p }
func gNamedPtr[T any](t T) (r T, p *T)         { r = t; p = &r; return }
func gOnePtr[T any](t T, k **T) T              { *k = &t; return t }
func gNamedOne[T any](t T, k **T) (r T)        { r = t; *k = &r; return }
func gLookup[T any](m map[int]T) (T, bool)     { v, ok := m[1]; return v, ok }
func gLookupR[T any](m map[int]T) (v T, ok bool) { v, ok = m[1]; return }
func gRecv[T any](c chan T, m map[int]T) T     { v, ok := <-c; if ok { m[2] = v }; return v }
func gAssert[T any](a any) (T, bool)           { v, ok := a.(T); return v, ok }
func nNamed(t [2]int) (r [2]int, g func() [2]int) { r = t; g = func() [2]int { return r }; return }
func nNamedPtr(t [2]int) (r [2]int, p *[2]int)  { r = t; p = &r; return }
func nNamedOne(t [2]int, k **[2]int) (r [2]int) { r = t; *k = &r; return }
func nNamedH(t H, k **H) (r H)                  { r = t; *k = &r; return }
func nOnePtr(t [2]int, k **[2]int) [2]int       { *k = &t; return t }
func nCapture(t [2]int) (r [2]int, set func())  { r = t; set = func() { r[0] = 50 }; return }
func look(m map[int][2]int) (v [2]int, ok bool) { v, ok = m[1]; return }
func lookH(m map[int]H) (H, bool)               { v, ok := m[1]; return v, ok }

func main() {
	A := func() [2]int { return [2]int{1, 2} }
	M := func() map[int][2]int { return map[int][2]int{1: A(), 2: {3, 4}} }
	try("map ok define", func() string { m := M(); y, ok := m[1]; y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok assign", func() string { m := M(); var y [2]int; var ok bool; y, ok = m[1]; y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok var", func() string { m := M(); var y, ok = m[1]; y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok if", func() string { m := M(); if y, ok := m[1]; ok { y[1] = 8; return fmt.Sprint(m, y) }; return "" })
	try("map ok reverse", func() string { m := M(); y, ok := m[1]; m[1] = [2]int{7, 7}; return fmt.Sprint(m, y, ok) })
	try("map ok to elem", func() string { m := M(); s := make([][2]int, 1); var ok bool; s[0], ok = m[1]; s[0][1] = 8; return fmt.Sprint(m, s, ok) })
	try("map ok to field", func() string { m := M(); h := &H{}; var ok bool; h.a, ok = m[1]; h.a[1] = 8; return fmt.Sprint(m, h.a, ok) })
	try("map ok read only", func() string { m := M(); y, ok := m[1]; return fmt.Sprint(m, y, ok) })
	try("map ok struct", func() string { m := map[int]H{1: {a: A()}}; y, ok := m[1]; y.a[1] = 8; y.n = 3; return fmt.Sprint(m, y, ok) })
	try("map ok struct if", func() string { m := map[int]H{1: {a: A()}}; if y, ok := m[1]; ok { y.a[1] = 8; m[2] = y }; return fmt.Sprint(m) })
	try("map ok named", func() string { m := map[int]Row{1: {1, 2}}; y, ok := m[1]; y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok nested", func() string { m := map[int][2][2]int{1: {{1, 2}, {3, 4}}}; y, ok := m[1]; y[0][1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok miss", func() string { m := M(); y, ok := m[9]; y[1] = 8; z, _ := m[9]; return fmt.Sprint(m, y, z, ok) })
	try("map ok return", func() string { m := M(); y, ok := look(m); y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok struct return", func() string { m := map[int]H{1: {a: A()}}; y, ok := lookH(m); y.a[1] = 8; return fmt.Sprint(m, y, ok) })
	try("map ok store", func() string { m, n := M(), M(); y, ok := m[1]; n[5] = y; y[0] = 6; return fmt.Sprint(m, n, ok) })
	try("map one", func() string { m := M(); y := m[1]; y[1] = 8; return fmt.Sprint(m, y) })
	try("map one struct", func() string { m := map[int]H{1: {a: A()}}; y := m[1]; y.a[1] = 8; return fmt.Sprint(m, y) })
	try("map range", func() string { m := map[int][2]int{1: A()}; for _, v := range m { v[0] = 9 }; return fmt.Sprint(m) })
	try("map range struct", func() string { m := map[int]H{1: {a: A()}}; for _, v := range m { v.a[0] = 9 }; return fmt.Sprint(m) })
	try("recv ok", func() string { c := make(chan [2]int, 2); x := A(); c <- x; c <- x; y, ok := <-c; y[0] = 9; z := <-c; return fmt.Sprint(x, y, z, ok) })
	try("assert ok", func() string { var a any = A(); y, ok := a.([2]int); y[0] = 9; return fmt.Sprint(a, y, ok) })
	try("assert one", func() string { var a any = A(); y := a.([2]int); y[0] = 9; return fmt.Sprint(a, y) })
	try("assert ok struct", func() string { var a any = H{a: A()}; y, ok := a.(H); y.a[0] = 9; return fmt.Sprint(a, y, ok) })
	try("type switch", func() string { var a any = A(); switch y := a.(type) { case [2]int: y[0] = 9; return fmt.Sprint(a, y) }; return "" })
	try("g lookup", func() string { m := M(); y, ok := gLookup(m); y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("g lookup named", func() string { m := M(); y, ok := gLookupR(m); y[1] = 8; return fmt.Sprint(m, y, ok) })
	try("g recv", func() string { m := M(); c := make(chan [2]int, 1); c <- A(); y := gRecv(c, m); y[1] = 8; return fmt.Sprint(m, y) })
	try("g assert", func() string { var a any = A(); y, ok := gAssert[[2]int](a); y[1] = 8; return fmt.Sprint(a, y, ok) })
	try("g named closure", func() string { x, g := gNamed(A()); x[0] = 9; return fmt.Sprint(x, g()) })
	try("g named explicit", func() string { x, g := gNamedExpl(A()); x[0] = 9; return fmt.Sprint(x, g()) })
	try("g local closure", func() string { x, g := gLocalCap(A()); x[0] = 9; return fmt.Sprint(x, g()) })
	try("g local ptr", func() string { x, p := gLocalPtr(A()); x[0] = 9; return fmt.Sprint(x, *p) })
	try("g named ptr", func() string { x, p := gNamedPtr(A()); x[0] = 9; return fmt.Sprint(x, *p) })
	try("g one ptr", func() string { var k *[2]int; x := gOnePtr(A(), &k); x[0] = 9; return fmt.Sprint(x, *k) })
	try("g named one ptr", func() string { var k *[2]int; x := gNamedOne(A(), &k); x[0] = 9; return fmt.Sprint(x, *k) })
	try("n named closure", func() string { x, g := nNamed(A()); x[0] = 9; return fmt.Sprint(x, g()) })
	try("n named ptr", func() string { x, p := nNamedPtr(A()); x[0] = 9; return fmt.Sprint(x, *p) })
	try("n named one ptr", func() string { var k *[2]int; x := nNamedOne(A(), &k); x[0] = 9; return fmt.Sprint(x, *k) })
	try("n named struct ptr", func() string { var k *H; x := nNamedH(H{a: A()}, &k); x.a[0] = 9; return fmt.Sprint(x, *k) })
	try("n one ptr", func() string { var k *[2]int; x := nOnePtr(A(), &k); x[0] = 9; return fmt.Sprint(x, *k) })
	try("n capture set", func() string { x, set := nCapture(A()); set(); return fmt.Sprint(x) })
	try("box get", func() string { b := &Box[[2]int]{A()}; x := b.Get(); x[0] = 9; return fmt.Sprint(x, b.v) })
	try("box val", func() string { b := &Box[[2]int]{A()}; x := b.Val(); x[0] = 9; return fmt.Sprint(x, b.v) })
	try("box two", func() string { b := &Box[[2]int]{A()}; x, y := b.Two(); x[0] = 9; y[1] = 8; return fmt.Sprint(x, y, b.v) })
	try("box swap", func() string { b := &Box[[2]int]{A()}; n := [2]int{5, 5}; o := b.Swap(n); n[0] = 6; o[0] = 9; return fmt.Sprint(o, n, b.v) })
}
