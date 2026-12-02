package main

import "fmt"

// Guards the write-visibility of a TYPE-SWITCH BINDING whose address is taken: the per-case
// binding (a go/types Implicits object, invisible to Defs) must be heap-boxed when its storage
// address escapes to a position that cannot ref-lower, so writes through the pointer land in the
// binding the body then reads back. The consumers here are METHODS deliberately: a method's
// pointer parameters never ref-lower (Phase A §10.1, DESIGN-zh-box-reduction), so the call sites
// must hand over a real aliasing ж pointer — the encoding/xml Decoder.translate shape, where the
// copy-box `Ꮡ(t1).of(…)` silently dropped the namespace translation.
//
// The same holds for a binding of a REFERENCE-shaped type (slice, map, pointer, chan, func, interface, type
// parameter), with or without a closure that captures it, and for the binding a RE-BIND arm declares (default,
// multi-type and nil arms, bound at the guard's interface type): `&v`, or a pointer-method value `v.Push`, must
// alias the binding itself. Each was a box of a copy (`var p = Ꮡ(v)`), so the write was lost: G's hunt R7 and
// P3's re-bind FOUND. A captured reference-shaped binding whose address is never taken is the near miss.

type name struct {
	space string
	local string
}

type start struct {
	n    name
	attr []name
}

type end struct {
	n name
}

type resolver struct {
	ns map[string]string
}

// fix is a METHOD, so its pointer parameter keeps the ж<name> form — the call site must alias.
func (r *resolver) fix(n *name) {
	if v, ok := r.ns[n.space]; ok {
		n.space = v
	}
}

// reset is the direct-&binding consumer: a METHOD taking the case type itself by pointer.
func (r *resolver) reset(e *end) {
	e.n.space = "reset"
}

func process(tok any, r *resolver) any {
	switch t1 := tok.(type) {
	case start:
		r.fix(&t1.n) // write through &t1.field must land in t1, not a boxed copy
		for i := range t1.attr {
			r.fix(&t1.attr[i]) // slice-element form aliases the shared backing (control)
		}
		return t1 // the xml `t = t1` read-back: re-boxes the (mutated) binding
	case end:
		p := &t1.n // a pointer INTO the binding held in a local
		p.space = "held"
		r.reset(&t1) // direct address of the binding itself
		return t1
	}
	return tok
}

type NS []int

func (s *NS) Push(x int) { *s = append(*s, x) }

type box struct{ n int }

func sliceArm(x any) {
	switch v := x.(type) {
	case NS:
		show := func() { fmt.Println("slice closure", v) }
		p := &v
		*p = append(*p, 7)
		push := v.Push
		push(8)
		show()
		fmt.Println("slice body", v)
	}
}

func mapArm(x any) {
	switch v := x.(type) {
	case map[string]int:
		count := func() int { return len(v) }
		p := &v
		*p = map[string]int{"a": 1, "b": 2}
		fmt.Println("map", count(), len(v))
	}
}

func pointerArm(x any) {
	switch v := x.(type) {
	case *box:
		get := func() int { return v.n }
		p := &v
		*p = &box{9}
		fmt.Println("pointer", get(), v.n)
	}
}

func chanFuncIfaceArms(x any) {
	switch v := x.(type) {
	case chan int:
		p := &v
		*p = make(chan int, 3)
		fmt.Println("chan", cap(v))
	case func() int:
		p := &v
		*p = func() int { return 42 }
		fmt.Println("func", v())
	case fmt.Stringer:
		p := &v
		*p = nil
		fmt.Println("iface", v == nil)
	}
}

func typeParamArm[T any](x any, next T) {
	switch v := x.(type) {
	case T:
		p := &v
		*p = next
		fmt.Println("type param", v)
	}
}

func rebindArms(x any) {
	switch v := x.(type) {
	case string:
		fmt.Println("string", v)
	case int, int8:
		p := &v
		*p = "multi changed"
		fmt.Println(v)
	case nil:
		p := &v
		*p = 5
		fmt.Println("nil arm", v)
	default:
		p := &v
		*p = 7
		fmt.Println("default", v)
	}
}

// Near misses: a captured slice binding that is only read, and a nil arm that only reads its binding.
func nearMisses(x any) {
	switch v := x.(type) {
	case NS:
		show := func() { fmt.Println("near miss", len(v), v) }
		show()
	case nil:
		fmt.Println("nil read", v)
	}
}

type named int

func (n named) String() string { return fmt.Sprint("named ", int(n)) }

func main() {
	sliceArm(NS{1})
	mapArm(map[string]int{})
	pointerArm(&box{1})
	chanFuncIfaceArms(make(chan int))
	chanFuncIfaceArms(func() int { return 1 })
	chanFuncIfaceArms(named(3))
	typeParamArm(1, 2)
	rebindArms(1)
	rebindArms(nil)
	rebindArms(1.5)
	nearMisses(NS{4, 5})
	nearMisses(nil)

	r := &resolver{ns: map[string]string{"a": "urn:a"}}

	s := process(start{n: name{space: "a", local: "x"}, attr: []name{{space: "a", local: "y"}}}, r).(start)
	fmt.Println(s.n.space, s.n.local)
	fmt.Println(s.attr[0].space, s.attr[0].local)

	e := process(end{n: name{space: "z", local: "w"}}, r).(end)
	fmt.Println(e.n.space, e.n.local)
}
