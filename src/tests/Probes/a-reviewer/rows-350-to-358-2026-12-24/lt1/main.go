// Unnamed structs over a function's own type: two functions, methods, closures and blocks that each declare a type of
// one name and use it inside an unnamed struct.
package main

import "fmt"

type R struct{}

type G[T any] struct{ v T }

func f1() any {
	type tmp struct{ A int }
	return struct {
		tmp
		ID any
	}{tmp{1}, "f1"}
}

func f2() any {
	type tmp struct {
		B string
		C int
	}
	return struct {
		tmp
		ID any
	}{tmp{"b", 2}, "f2"}
}

func f3() any {
	type tmp int
	return struct {
		tmp
		ID any
	}{7, "f3"}
}

func (R) M1() any {
	type tmp struct{ X, Y int }
	v := struct {
		tmp
		ID any
	}{}
	v.X, v.Y, v.ID = 3, 4, "M1"
	return v
}

func (*R) M2() any {
	type tmp struct{ Z []string }
	v := struct {
		tmp
		ID any
	}{}
	v.Z, v.ID = []string{"z"}, "M2"
	return v
}

func (g G[T]) M() any {
	type tmp struct{ V T }
	return struct {
		tmp
		ID any
	}{tmp{g.v}, "G.M"}
}

func gen[T any](x T) any {
	type tmp struct{ V T }
	return struct {
		tmp
		ID any
	}{tmp{x}, "gen"}
}

func field() (any, any) {
	a := func() any {
		type tmp struct{ A int }
		return struct{ F tmp }{tmp{1}}
	}
	b := func() any {
		type tmp struct{ B string }
		return struct{ F tmp }{tmp{"b"}}
	}
	return a(), b()
}

func blocks(k int) any {
	type tmp struct{ Outer int }
	if k == 1 {
		type tmp struct{ Inner string }
		return struct {
			tmp
			ID any
		}{tmp{"in"}, "inner"}
	}
	return struct {
		tmp
		ID any
	}{tmp{9}, "outer"}
}

func ptrs() (any, any) {
	one := func() any {
		type tmp struct{ A int }
		return struct {
			*tmp
			L []tmp
			M map[string]tmp
		}{&tmp{1}, []tmp{{2}}, map[string]tmp{"k": {3}}}
	}
	two := func() any {
		type tmp struct{ B string }
		return struct {
			*tmp
			L []tmp
			M map[string]tmp
		}{&tmp{"p"}, []tmp{{"l"}}, map[string]tmp{"k": {"m"}}}
	}
	return one(), two()
}

func back1() string {
	type tmp struct{ A int }
	type named struct {
		tmp
		ID any
	}
	u := struct {
		tmp
		ID any
	}{tmp{5}, "u"}
	n := named(u)
	n.A++
	u2 := struct {
		tmp
		ID any
	}(n)
	return fmt.Sprint(u, n, u2, u2 == u, u2.tmp == tmp{6})
}

func back2() string {
	type tmp struct{ A string }
	type named struct {
		tmp
		ID any
	}
	u := struct {
		tmp
		ID any
	}{tmp{"s"}, "u"}
	n := named(u)
	n.A += "!"
	u2 := struct {
		tmp
		ID any
	}(n)
	return fmt.Sprint(u, n, u2, u2 == u, u2.tmp == tmp{"s!"})
}

func sw1(v any) string {
	type tmp struct{ A int }
	switch x := v.(type) {
	case struct {
		tmp
		ID any
	}:
		return fmt.Sprint("sw1 mine ", x.A)
	case nil:
		return "sw1 made " + sw1(struct {
			tmp
			ID any
		}{tmp{1}, nil})
	}
	return "sw1 other"
}

func sw2(v any) string {
	type tmp struct{ A int }
	switch x := v.(type) {
	case struct {
		tmp
		ID any
	}:
		return fmt.Sprint("sw2 mine ", x.A)
	case nil:
		return "sw2 made " + sw2(struct {
			tmp
			ID any
		}{tmp{2}, nil})
	}
	return "sw2 other"
}

func iface1() string {
	type tmp struct{ A int }
	var i interface{ Get() tmp }
	return fmt.Sprintf("%v %T", i == nil, func(x interface{ Get() tmp }) {})
}

func iface2() string {
	type tmp struct{ A string }
	var i interface{ Get() tmp }
	return fmt.Sprintf("%v %T", i == nil, func(x interface{ Get() tmp }) {})
}

func same(a, b any) bool { return fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b) }

func eq(a, b any) (r string) {
	defer func() {
		if recover() != nil {
			r = "panic"
		}
	}()
	return fmt.Sprint(a == b)
}

func main() {
	fmt.Printf("01 %v %+v\n", f1(), f1())
	fmt.Printf("02 %v %+v\n", f2(), f2())
	fmt.Printf("03 %v %+v\n", f3(), f3())
	fmt.Printf("04 %v %+v\n", R{}.M1(), R{}.M1())
	fmt.Printf("05 %v %+v\n", (&R{}).M2(), (&R{}).M2())
	fmt.Printf("06 %v %+v\n", G[int]{1}.M(), G[string]{"s"}.M())
	fmt.Printf("07 %v %+v\n", gen(1.5), gen([2]int{1, 2}))
	a, b := field()
	fmt.Printf("08 %v %+v\n", a, b)
	fmt.Printf("09 %v %+v\n", blocks(1), blocks(2))
	p, q := ptrs()
	fmt.Printf("10 %+v %+v\n", p.(interface{}) != nil, q != nil)
	fmt.Println("11", back1())
	fmt.Println("12", back2())
	fmt.Println("13", sw1(nil), "|", sw2(nil), "|", sw1(f1()), "|", sw2(f2()))
	fmt.Println("14", iface1(), "|", iface2())
	fmt.Println("15", same(f1(), f2()), eq(f1(), f2()), eq(f1(), f1()), eq(f1(), R{}.M1()), eq(a, b), eq(blocks(1), blocks(2)))
	fmt.Println("16", eq(gen(1), gen(1)), eq(gen(1), gen("s")), eq(G[int]{1}.M(), G[int]{1}.M()), eq(G[int]{1}.M(), gen(1)))
	_, isF1 := f2().(struct {
		A  int
		ID any
	})
	fmt.Println("17", isF1)
}
