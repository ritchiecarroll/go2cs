// Package bind takes method values from nil interfaces in many places. Go panics where the value is taken. A C# delegate over nil
// does too, unless nothing reads it: an optimized build drops it with the check.
package bind

import (
	"fmt"

	"NilInterfaceMethodValue/lib"
)

type Speaker interface {
	Speak() string
	With(int, ...string) (int, error)
}
type S struct{ Speaker }
type Named struct{ Sp Speaker }
type D struct{ S }
type DP struct{ *S }
type G[T any] struct {
	Speaker
	v T
}

type M map[string]Speaker

func try(name string, f func()) {
	defer func() {
		r := recover()
		_, isErr := r.(error)
		fmt.Println(name, r != nil, isErr, r)
	}()
	f()
	fmt.Print("not at the bind: ")
}

var keep func() string
var keepW func(int, ...string) (int, error)
var pkg Speaker

func get() Speaker { return nil }
func gen[T Speaker](t T) {
	f := t.Speak
	_ = f
}
func genK[T Speaker](t T) { keep = t.Speak }

// Run takes them.
func Run() {
	var s Speaker
	var n Named
	var st S
	var d D
	var g G[int]

	arr := [2]Speaker{}
	sl := []Speaker{nil}
	m := M{}
	try("var", func() { f := s.Speak; _ = f })
	try("var decl", func() { var f = s.Speak; _ = f })
	try("var typed", func() { var f func() string = s.Speak; _ = f })
	try("two", func() { f, h := s.Speak, s.With; _, _ = f, h })
	try("assign", func() { var f func() string; f = s.Speak; _ = f })
	try("variadic", func() { f := s.With; _ = f })
	try("field", func() { f := n.Sp.Speak; _ = f })
	try("array", func() { f := arr[1].Speak; _ = f })
	try("slice", func() { f := sl[0].Speak; _ = f })
	try("map", func() { f := m["x"].Speak; _ = f })
	try("call", func() { f := get().Speak; _ = f })
	try("package", func() { f := pkg.Speak; _ = f })
	try("blank", func() { _ = s.Speak })
	try("named embed", func() { f := st.Speaker.Speak; _ = f })
	try("generic", func() { gen(s) })
	try("branch", func() {
		if f := s.Speak; len(sl) == 1 {
			_ = f
		}
	})
	try("overwritten", func() { f := s.Speak; f = nil; _ = f })
	try("closure", func() { f := s.Speak; h := func() { f() }; _ = h })
	try("embed", func() { f := st.Speak; _ = f })
	try("embed keep", func() { keep = st.Speak })
	try("embed with", func() { keepW = st.With })
	try("embed blank", func() { _ = st.Speak })
	try("deep", func() { keep = d.Speak })
	try("deep unused", func() { f := d.Speak; _ = f })
	try("deep pointer nil", func() { keep = DP{}.Speak })
	try("deep pointer", func() { keep = DP{&st}.Speak })
	try("generic embed", func() { keep = g.Speak })
	try("generic pointer", func() { keep = (&g).Speak })
	try("pointer", func() { keep = (&st).Speak })
	try("pointer deep", func() { p := &d; keep = p.Speak })
	try("nil pointer", func() { var p *S; keep = p.Speak })
	try("literal", func() { keep = S{}.Speak })
	try("lib", func() { keep = lib.Pub{}.Speak })
	try("lib hidden", func() { keep = lib.Hid{}.Speak })
	try("lib deep", func() { keep = lib.Deep{}.Speak })
	try("lib pdeep", func() { keep = lib.PTwo{}.Speak })
	try("lib pointers", func() { keep = (&lib.Hid{}).Speak })
	try("lib deep pointer", func() { keep = (&lib.Deep{}).Speak })
	try("lib generic", func() { keep = lib.Gen[int]{}.Speak })
	try("constraint", func() { genK(s) })
	try("constraint embed", func() { genK(st) })
	try("as value", func() { var x Speaker = st; keep = x.Speak })
	try("argument", func() { func(f func() string) {}(st.Speak) })
	try("composite", func() { x := []func() string{st.Speak}; _ = x })
	try("return", func() { _ = func() func() string { return d.Speak }() })
	try("defer", func() { defer st.Speak(); fmt.Print("after ") })
	try("defer var", func() { defer s.Speak(); fmt.Print("after ") })
	try("expr", func() { f := S.Speak; _ = f(st) })
	try("expr unused", func() { f := S.Speak; _ = f })
	try("iface expr", func() { f := Speaker.Speak; _ = f })
	fmt.Println(keep == nil, keepW == nil)
}
