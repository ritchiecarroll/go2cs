package main

import (
	"fmt"

	l2 "P34C/lib"
)

type Flag bool
type Name string
type AF = Flag
type AN = Name
type Deep Flag
type Text Name

func (f Flag) String() string {
	if f {
		return "on"
	}
	return "off"
}

const cB = true
const cS = "cs"

func kind(v any) string {
	switch v.(type) {
	case Flag:
		return "Flag"
	case Name:
		return "Name"
	case Deep:
		return "Deep"
	case Text:
		return "Text"
	case l2.Flag:
		return "lib.Flag"
	case l2.Name:
		return "lib.Name"
	case bool:
		return "bool"
	case string:
		return "string"
	}
	return fmt.Sprintf("%T", v)
}

type holder struct {
	f func(int) Flag
	n func(...string) Name
}

func use[T any](f func() T) string { return kind(f()) }

func main() {
	x := 3
	// 1: parameters of each form
	p1 := func(a int, b string) Flag { return a > 1 }
	p2 := func(xs ...int) Name { return "v" }
	p3 := func(p *int) Flag { return *p > 2 && cB }
	p4 := func(a, b int) Name { return cS + "!" }
	p5 := func(f func() bool) Flag { return !cB }
	fmt.Println("1", kind(p1(2, "")), kind(p2(1, 2)), kind(p3(&x)), kind(p4(1, 2)), kind(p5(nil)), p1(2, ""), p3(&x), p5(nil), p2(), p4(0, 0))

	// 2: named results, aliases, types over defined types
	n1 := func() (r Flag) { return true }
	n2 := func() (r Flag) { r = x > 1; return }
	n3 := func() (r Name) { return "n" + cS }
	a1 := func() AF { return x > 1 }
	a2 := func() AN { return "al" }
	d1 := func() Deep { return x == 3 }
	d2 := func() Text { return cS }
	fmt.Println("2", kind(n1()), kind(n2()), kind(n3()), kind(a1()), kind(a2()), kind(d1()), kind(d2()), n1(), a1(), d1(), d2())

	// 3: blocks, switches, recursion, a literal in a literal
	b1 := func(n int) Flag {
		if n > 5 {
			return true
		}
		switch {
		case n < 0:
			return false
		}
		for i := 0; i < n; i++ {
			if i == 2 {
				return i > 1
			}
		}
		return n == 0
	}
	var rec func(n int) Flag
	rec = func(n int) Flag {
		if n == 0 {
			return true
		}
		return !rec(n - 1)
	}
	b3 := func() Name {
		in := func() Name { return "in" }
		if in() == "in" {
			return "out"
		}
		return in()
	}
	b4 := func() func() Flag { return func() Flag { return true } }
	fmt.Println("3", kind(b1(9)), kind(b1(-1)), kind(b1(4)), kind(b1(0)), kind(rec(3)), kind(b3()), kind(b4()()), b1(9), b1(-1), b1(4), b1(1), rec(3), rec(4), b3())

	// 4: a local type, the other package's types under another import name
	type local bool
	type ltext string
	lc := func() local { return x > 1 }
	lt := func() ltext { return "lt" }
	o1 := func() l2.Flag { return l2.On }
	o2 := func() l2.Name { return l2.Tag + "s" }
	o3 := func(a int) l2.Flag { return a > 1 }
	fmt.Println("4", fmt.Sprintf("%T %T", lc(), lt()), lc(), lt(), kind(o1()), kind(o2()), kind(o3(2)), o1(), o2(), o3(0))

	// 5: fields, a declared variable, several variables, a generic call
	h := holder{}
	h.f = func(a int) Flag { return a > 0 }
	h.n = func(xs ...string) Name { return "h" }
	var v1 func() Flag = func() Flag { return true }
	var v2, v3 = func() Flag { return false }, func() Name { return "v3" }
	q1, q2 := func() Flag { return x > 0 }, func() Name { return cS }
	fmt.Println("5", kind(h.f(1)), kind(h.n()), kind(v1()), kind(v2()), kind(v3()), kind(q1()), kind(q2()), use(q1), use(q2), use(func() Flag { return true }), h.f(1), v2(), q1())

	// 6: the value goes on as its type
	m := map[Flag]int{}
	m[q1()]++
	m[func() Flag { return false }()]++
	var e any = p1(5, "")
	_, isFlag := e.(Flag)
	_, isBool := e.(bool)
	s := fmt.Sprint(p1(5, ""), p1(0, ""), p2(), d1())
	fmt.Println("6", len(m), m[true], m[false], isFlag, isBool, s, fmt.Sprintf("%v %s %T", n1(), n1(), n1()))
}
