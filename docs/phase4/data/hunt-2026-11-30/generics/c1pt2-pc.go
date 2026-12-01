package main

import "fmt"

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

type Mode struct{ s string }

func (m *Mode) Set(s string) { m.s = s }
func (m Mode) Get() string   { return "mode:" + m.s }

type holder[T any] struct{ ptr *T }

func set[T any, PT SetGetter[T]](p PT, s string) { p.Set(s) }

// a: PT(v) on a *T parameter, used at once
func direct[T any, PT SetGetter[T]](v *T, s string) string {
	PT(v).Set(s)
	return PT(v).Get()
}

// b: PT(v) on a *T local and on a field
func local[T any, PT SetGetter[T]](h holder[T], s string) string {
	v := new(T)
	q := PT(v)
	q.Set(s)
	PT(h.ptr).Set(s + "h")
	return q.Get() + " " + PT(h.ptr).Get()
}

// c: a PT parameter captured by a closure that calls its methods and returns it
func cl[T any, PT SetGetter[T]](p PT) string {
	f := func() string { p.Set("c"); return p.Get() }
	g := func() PT { return p }
	return f() + " " + g().Get()
}

// d: inferred calls with a PT argument
func inf[T any, PT SetGetter[T]](p PT) string {
	var v T
	set(p, "p")
	set(PT(&v), "v")
	q := p
	set(q, "q")
	return p.Get() + " " + PT(&v).Get()
}

func main() {
	var m Mode
	fmt.Println(direct(&m, "d"))
	fmt.Println(local(holder[Mode]{&m}, "l"))
	fmt.Println(cl(&m))
	fmt.Println(inf(&m))
}
