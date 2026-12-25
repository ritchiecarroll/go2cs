// A func literal with a defined bool or string result, whose return arms are untyped.
package main

import (
	"fmt"

	"P34A/lib"
)

type Flag bool
type Name string

func (f Flag) String() string {
	if f {
		return "on"
	}
	return "off"
}
func (n Name) Len() int { return len(n) }

const cB = true
const cS = "cs"
const typedB Flag = true

func call[T any](f func() T) T { return f() }

func kind(v any) string {
	switch v.(type) {
	case Flag:
		return "Flag"
	case Name:
		return "Name"
	case bool:
		return "bool"
	case string:
		return "string"
	case lib.Flag:
		return "lib.Flag"
	case lib.Name:
		return "lib.Name"
	case func() Flag:
		return "func() Flag"
	case func() Name:
		return "func() Name"
	case func() bool:
		return "func() bool"
	case func() string:
		return "func() string"
	}
	return fmt.Sprintf("%T", v)
}

func ret() func() Flag { return func() Flag { return true } }
func retAny() any      { return func() Flag { return true } }

type holder struct{ f any }

func mk() map[string]any { return map[string]any{"k": func() Flag { return false }} }
func any2(v any) any     { return v }

func main() {
	x := 3
	f1 := func() Flag { return cB }
	f2 := func() Flag { return x > 2 }
	f3 := func() Flag { return !cB }
	f4 := func() Name { return cS + "x" }
	f5 := func() Name { return "a" + "b" }
	f6 := func() Name { return "lit" }
	fmt.Println(1, kind(f1), kind(f1()), kind(f2()), kind(f3()), kind(f4), kind(f4()), kind(f5()), kind(f6()))

	a := []any{f1, f4, f1(), f6()}
	fmt.Println(2, kind(call(f1)), kind(call(f4)), kind(a[0]), kind(a[1]), kind(a[2]), kind(a[3]), fmt.Sprint(f1(), f3()), f6().Len())
	fmt.Printf("3 %T %T %v %v\n", f2, f5, f2(), f5())

	f7 := func(n int) Flag {
		if n > 0 {
			return typedB
		}
		return false
	}
	f8 := func(n int) Name {
		if n > 0 {
			return Name("t")
		}
		return "u"
	}
	f9 := func(n int) Flag {
		if n > 0 {
			return n > 5
		}
		return Flag(n == 0)
	}
	fmt.Println(4, kind(f7(1)), kind(f7(0)), kind(f8(1)), kind(f8(0)), f8(0).Len(), kind(f9(9)), fmt.Sprint(f7(0), f9(0)))

	g1 := func() lib.Flag { return true }
	g2 := func() lib.Name { return "n" }
	var g3 func() Flag = func() Flag { return true }
	g4 := f1
	g4 = func() Flag { return false }
	g5 := func(s string) Flag { return s == "a" }
	fmt.Println(5, kind(g1()), kind(g2()), kind(g3()), kind(g4), kind(g4()), kind(any(g1)), kind(g5("a")))

	h := any(func() Flag { return true })
	hs := []any{func() Name { return "s" }, func() Flag { return x == 3 }}
	im := func() Flag { return true }()
	im2 := func() Name { return "im" }()
	fmt.Println(6, kind(h), kind(hs[0]), kind(hs[1]), kind(im), kind(im2), kind(call(func() Flag { return true })), kind(call(func() Name { return "c" })))

	fmt.Println(7, kind(ret()), kind(ret()()), kind(retAny()), kind(holder{f: func() Flag { return true }}.f), kind(mk()["k"]), kind(any2(func() Name { return "z" })))

	q := func() (Flag, int) { return x > 1, 1 }
	r := func() (Name, error) { return "r", nil }
	qv, _ := q()
	rv, _ := r()
	fmt.Println(8, kind(qv), kind(rv), fmt.Sprintf("%T %T", q, r))
}
