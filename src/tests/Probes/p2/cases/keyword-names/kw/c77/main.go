// TypeParamInterfaceConversion guards a value of TYPE-PARAMETER type converted to an ordinary interface its
// constraint does not embed: `var s fmt.Stringer = v` under `T interface{ String() string }`, and `var n namer = v`
// under a constraint with more methods than namer. C# checks the constraint nominally, so the bare value did not
// compile (CS0266, CS1503, CS0029) and the explicit `fmt.Stringer(v)` was a cast that threw at run time; the value
// now goes through `any` and the run-time interface assert. Every site Go converts at is here: assignment,
// explicit conversion, return, call argument, slice, map, channel and struct-field elements, a multi-value
// return, a method of a generic type, error as the target, a pointer type argument and a typed nil one. The
// controls (a constraint that embeds the interface, one that inherits it as a structural base) compile at master
// (P3's FOUND 3 of 2026-12-02; COORD 080655Z).
package main

import (
	"errors"
	"fmt"
	"strings"
)

type namer interface{ lock() string }

type namer2 interface {
	lock() string
	event() int
}

type embeds interface {
	namer
	event() int
}

type V struct{ n int }

func (v V) lock() string { return fmt.Sprint("v", v.n) }
func (v V) event() int   { return v.n }

type P struct{ n int }

func (p *P) lock() string {
	if p == nil {
		return "nil-p"
	}
	return fmt.Sprint("p", p.n)
}
func (p *P) event() int { return 9 }

type N int

func (n N) String() string { return fmt.Sprint("n", int(n)) }

type S struct{ s string }

func (s S) String() string { return "s:" + s.s }

func (s *S) checked(v string) { s.s = v }

type E struct{ msg string }

func (e E) Error() string { return "e:" + e.msg }

// The shape a user writes: a methods-only constraint spelled inline, the value handed to fmt.Stringer.
func show[T interface{ String() string }](v T) string {
	var s fmt.Stringer = v
	return s.String()
}

func join[T interface{ String() string }](vs []T) string {
	var b strings.Builder
	for _, v := range vs {
		b.WriteString(fmt.Stringer(v).String())
		b.WriteString(";")
	}
	return b.String()
}

func many[T interface{ String() string }](vs ...T) []fmt.Stringer {
	out := []fmt.Stringer{}
	for _, v := range vs {
		out = append(out, v)
	}
	return out
}

// A constraint with more methods than the interface.
func assign[T namer2](v T) string {
	var n namer = v
	return n.lock()
}

func explicit[T namer2](v T) string { return namer(v).lock() }

func ret[T namer2](v T) namer { return v }

func take(n namer) string { return n.lock() }

func arg[T namer2](v T) string { return take(v) }

func elems[T namer2](v T) string {
	s := []namer{v, v}
	m := map[string]namer{"k": v}
	c := make(chan namer, 1)
	c <- v
	type holder struct{ n namer }
	h := holder{n: v}
	return s[1].lock() + m["k"].lock() + (<-c).lock() + h.n.lock()
}

func multi[T namer2](v T) (namer, int) { return v, v.event() }

type box[T namer2] struct{ v T }

func (b box[T]) get() namer { return b.v }

func asErr[T interface{ Error() string }](v T) error { return v }

// An INTERFACE type argument: holding nil it is Go's nil interface after the conversion too (P3's MUST-FIX of
// 2026-12-02, the assert panicked on it), implicit and explicit.
func toNamer[T namer2](v T) namer { return namer(v) }

func ifaceArg() {
	var b namer2
	fmt.Println(ret(b) == nil, toNamer(b) == nil)
	b = V{14}
	fmt.Println(ret(b).lock(), toNamer(b).lock())
}

// A constraint with a TYPE TERM beside the method (`~string`): its C# interface takes the implementer as a type
// argument, and the conversion takes the same route (P3's pl, COORD 113319Z, at the union with class C).
type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type stringer interface {
	~string
	String() string
}

func termAssign[T stringer](t T) string {
	var s fmt.Stringer = t
	return s.String()
}

func termReturn[T stringer](t T) fmt.Stringer { return t }

func termExplicit[T stringer](t T) string { return fmt.Stringer(t).String() }

// Controls: the constraint embeds namer; the constraint inherits fmt.Stringer as a structural base.
func control[T embeds](v T) namer { return v }

type setter interface {
	String() string
	checked(string)
}

func reset[T setter](v T) fmt.Stringer {
	v.checked("z")
	return v
}

func main() {
	fmt.Println(show(N(1)), show(S{"a"}))
	fmt.Println(join([]N{2, 3}))
	for _, s := range many(S{"b"}, S{"c"}) {
		fmt.Print(s.String(), " ")
	}
	fmt.Println()
	fmt.Println(assign(V{1}), assign(&P{2}), explicit(V{3}), explicit(&P{4}))
	fmt.Println(ret(V{5}).lock(), ret(&P{6}).lock())
	var np *P
	fmt.Println(ret(np).lock(), ret(np) == nil, arg(np))
	fmt.Println(arg(V{7}), arg(&P{8}))
	fmt.Println(elems(V{9}), elems(&P{10}))
	n, x := multi(V{11})
	fmt.Println(n.lock(), x)
	fmt.Println(box[V]{V{12}}.get().lock())
	err := asErr(E{"x"})
	fmt.Println(err, errors.Is(err, err))
	fmt.Println(control(V{13}).lock(), control(np).lock())
	fmt.Println(reset(&S{"y"}).String())
	ifaceArg()
	fmt.Println(termAssign(Mode("a")), termReturn(Mode("b")).String(), termExplicit(Mode("c")))
}
