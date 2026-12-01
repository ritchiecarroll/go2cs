package main

import "fmt"

type NS []int

func (s *NS) Push(x int) { *s = append(*s, x) }

func set(p *any, x any) { *p = x }

// a: an outer v in the same function, so the binding is a second v
func a(x any) {
	v := 1
	fmt.Print("a ", v)
	switch v := x.(type) {
	case int, string:
		p := &v
		*p = "changed"
		fmt.Println("", v)
	default:
		p := &v
		*p = 7
		fmt.Println("", v)
	}
}

// b: two switches in one function, both re-bind arms take the address
func b(x, y any) {
	switch v := x.(type) {
	default:
		set(&v, 1)
		fmt.Print("b ", v)
	}
	switch v := y.(type) {
	default:
		set(&v, 2)
		fmt.Println("", v)
	}
}

func get() any { return 1.5 }

// c: the guard is a call; the nil arm takes the address
func c() {
	switch v := get().(type) {
	case nil:
		fmt.Println("c nil")
	default:
		set(&v, "c")
		fmt.Println("c", v)
	}
	var n any
	switch v := n.(type) {
	case nil:
		p := &v
		*p = 3
		fmt.Println("c nil arm", v)
	}
}

// d: a closure in a re-bind arm takes the address; a deferred call takes it
func d(x any) (out any) {
	switch v := x.(type) {
	case int, bool:
		f := func() { p := &v; *p = "closure" }
		f()
		fmt.Println("d", v)
		defer func() { out = v }()
		defer set(&v, "deferred")
	}
	return nil
}

// e: a nested switch with the same binding name
func e(x any) {
	switch v := x.(type) {
	default:
		set(&v, NS{1})
		switch v := v.(type) {
		case NS:
			p := &v
			*p = append(*p, 2)
			fmt.Println("e inner", v)
		}
		fmt.Println("e outer", v)
	}
}

// f: in a loop, each pass has its own binding; the pointers are kept
func f(xs []any) {
	var ps []*any
	for _, x := range xs {
		switch v := x.(type) {
		default:
			ps = append(ps, &v)
		}
	}
	*ps[0] = "first"
	fmt.Println("f", *ps[0], *ps[1], xs[0])
}

// g: a single-type arm: a pointer-method call in a closure, and a plain call
func g(x any) {
	switch v := x.(type) {
	case NS:
		add := func() { v.Push(5) }
		add()
		v.Push(6)
		fmt.Println("g", v)
	}
}

// h: a re-bind arm that only assigns and reads (no address): control
func h(x any) {
	switch v := x.(type) {
	case int, string:
		v = 9
		fmt.Println("h", v)
	}
}

// i: a generic guard
func i[T any](t T) {
	switch v := any(t).(type) {
	case int, string:
		set(&v, "generic")
		fmt.Println("i", v)
	case []T:
		p := &v
		*p = append(*p, t)
		fmt.Println("i slice", len(v))
	}
}

func main() {
	a(2)
	a(2.5)
	b(0, 0)
	c()
	fmt.Println(d(4))
	e(0)
	f([]any{1, 2})
	g(NS{4})
	h("s")
	i(3)
	i([]int{1})
}
