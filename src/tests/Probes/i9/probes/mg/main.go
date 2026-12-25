package main

import "fmt"

type holder struct{ cells [2]int }

func asGet[T any](a any) (T, bool)                { v, ok := a.(T); return v, ok }
func asNamed[T any](a any) (v T, ok bool)         { v, ok = a.(T); return }
func asOne[T any](a any) T                        { v := a.(T); return v }
func asWrite[T ~[2]int](a any) T                  { v, ok := a.(T); if ok { v[0] = 9 }; return v }
func asPtr[T any](a any) *T                       { v, _ := a.(T); return &v }
func asStore[T any](a any, m map[int]T)           { v, ok := a.(T); if ok { m[1] = v } }
func asClosure[T any](a any) func() T             { v, _ := a.(T); return func() T { return v } }
func asSwitch[T any](a any) T                     { switch v := a.(type) { case T: return v }; panic(0) }
func asTwice[T any](a any) (T, T)                 { v, _ := a.(T); return v, v }
func rcGet[T any](c chan T) (T, bool)             { v, ok := <-c; return v, ok }
func rcWrite[T ~[2]int](c chan T, x T) (T, T)     { c <- x; c <- x; v, _ := <-c; v[0] = 9; w, _ := <-c; return v, w }
func rcTwice[T any](c chan T) (T, T)              { v, _ := <-c; return v, v }
func rcPtr[T any](c chan T) (*T, T)               { v, _ := <-c; return &v, v }
func mpWrite[V ~[2]int](m map[int]V) V            { v, ok := m[1]; if ok { v[0] = 9 }; return v }
func mpPtr[V any](m map[int]V) *V                 { v, _ := m[1]; return &v }
func mpClosure[V any](m map[int]V) func() V       { v, _ := m[1]; return func() V { return v } }
func mpTwice[V any](m map[int]V) (V, V)           { v, _ := m[1]; return v, v }
func mpStore[V any](m, n map[int]V)               { if v, ok := m[1]; ok { n[1] = v; n[2] = v } }
func mpSend[V any](m map[int]V, c chan V)         { if v, ok := m[1]; ok { c <- v } }
func mpAppend[V any](m map[int]V, s []V) []V      { if v, ok := m[1]; ok { s = append(s, v, v) }; return s }
func mpAny[V any](m map[int]V) (any, bool)        { v, ok := m[1]; return v, ok }
func mpLoop[V any](m map[int]V) (r []V)           { for i := 0; i < 3; i++ { if v, ok := m[1]; ok { r = append(r, v) } }; return }
func mpCall[V any](m map[int]V, f func(V)) V      { v, _ := m[1]; f(v); return v }
func mpDelete[V any](m map[int]V) V               { v, ok := m[1]; if ok { delete(m, 1) }; return v }
func mpCmp[V comparable](m map[int]V, f func()) bool { v, ok := m[1]; f(); w, _ := m[1]; return ok && v == w }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

func main() {
	A := [2]int{1, 2}
	S := fmt.Sprint
	box := func() any { return [2]int{1, 2} }
	M := func() map[int][2]int { return map[int][2]int{1: {1, 2}} }
	try("as get", func() string { a := box(); v, ok := asGet[[2]int](a); v[0] = 9; return S(a, v, ok) })
	try("as named", func() string { a := box(); v, ok := asNamed[[2]int](a); v[0] = 9; return S(a, v, ok) })
	try("as one", func() string { a := box(); v := asOne[[2]int](a); v[0] = 9; return S(a, v) })
	try("as write", func() string { a := box(); v := asWrite[[2]int](a); return S(a, v) })
	try("as ptr", func() string { a := box(); v := asPtr[[2]int](a); v[0] = 9; return S(a, *v) })
	try("as store", func() string { a := box(); m := M(); asStore(a, m); x := m[1]; x[0] = 9; return S(a, m) })
	try("as closure", func() string { a := box(); g := asClosure[[2]int](a); v := g(); v[0] = 9; return S(a, v, g()) })
	try("as switch", func() string { a := box(); v := asSwitch[[2]int](a); v[0] = 9; return S(a, v) })
	try("as twice", func() string { a := box(); v, w := asTwice[[2]int](a); v[0] = 9; return S(a, v, w) })
	try("as struct", func() string { var a any = holder{A}; v, _ := asGet[holder](a); v.cells[0] = 9; return S(a, v) })
	C := func(n int) chan [2]int { c := make(chan [2]int, 4); for i := 0; i < n; i++ { c <- A }; return c }
	try("rc get", func() string { c := C(2); v, _ := rcGet(c); v[0] = 9; w, _ := rcGet(c); return S(v, w, A) })
	try("rc write", func() string { v, w := rcWrite(C(0), A); return S(v, w, A) })
	try("rc twice", func() string { v, w := rcTwice(C(1)); v[0] = 9; return S(v, w, A) })
	try("rc ptr", func() string { v, w := rcPtr(C(1)); v[0] = 9; return S(*v, w) })
	try("mp write", func() string { m := M(); v := mpWrite(m); return S(m, v) })
	try("mp ptr", func() string { m := M(); v := mpPtr(m); v[0] = 9; return S(m, *v) })
	try("mp closure", func() string { m := M(); g := mpClosure(m); v := g(); v[0] = 9; return S(m, v, g()) })
	try("mp twice", func() string { m := M(); v, w := mpTwice(m); v[0] = 9; return S(m, v, w) })
	try("mp store", func() string { m, n := M(), M(); mpStore(m, n); x, _ := n[1]; x[0] = 9; return S(m, n, x) })
	try("mp send", func() string { m := M(); c := C(0); mpSend(m, c); v := <-c; v[0] = 9; return S(m, v) })
	try("mp append", func() string { m := M(); s := mpAppend(m, nil); s[0][0] = 9; return S(m, s) })
	try("mp any", func() string { m := M(); v, _ := mpAny(m); w := v.([2]int); w[0] = 9; return S(m, v, w) })
	try("mp loop", func() string { m := M(); r := mpLoop(m); r[0][0] = 9; return S(m, r) })
	try("mp call", func() string { m := M(); v := mpCall(m, func(x [2]int) { x[0] = 7; m[1] = [2]int{5, 5} }); v[1] = 9; return S(m, v) })
	try("mp delete", func() string { m := M(); v := mpDelete(m); v[0] = 9; return S(m, v) })
	try("mp cmp", func() string { m := M(); return S(mpCmp(m, func() {}), mpCmp(m, func() { m[1] = [2]int{9, 9} })) })
	try("mp struct", func() string { m := map[int]holder{1: {A}}; v, w := mpTwice(m); v.cells[0] = 9; return S(m, v, w) })
}
