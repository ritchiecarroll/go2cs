package main

import "fmt"

// A file before Go 1.22 has one loop variable per loop. When that variable outlives an iteration (its
// address is taken, or a closure reads it) it is declared once, before the loop, and assigned each pass.
// A range operand written as an anonymous-struct composite literal is lifted to a C# type only when the
// operand is converted, which came after that declaration, so the declaration spelled the raw Go type
// (testify assert's assertion_order_test, go 1.17).

type named struct {
	n int
	s string
}

func main() {
	// An interface-typed field, the testify table shape; closures share the one loop variable, so each
	// prints the last case.
	var fs []func() string
	for _, c := range []struct {
		collection interface{}
		msg        string
	}{
		{collection: []int{2, 1}, msg: "ints"},
		{collection: struct{}{}, msg: "empty"},
	} {
		fs = append(fs, func() string { return fmt.Sprintf("%v %s", c.collection, c.msg) })
	}
	for _, f := range fs {
		fmt.Println("captured:", f())
	}

	// Plain fields, address taken: every stored pointer is the same variable.
	var ps []*struct {
		a int
		m string
	}
	for _, c := range []struct {
		a int
		m string
	}{{1, "x"}, {2, "y"}} {
		ps = append(ps, &c)
	}
	fmt.Println("pointers:", ps[0].a, ps[0].m, ps[1].a, ps[1].m, ps[0] == ps[1])

	// An array literal operand and an index key that also escapes.
	var ks []*int
	for i, c := range [2]struct{ v float64 }{{1.5}, {2.5}} {
		ks = append(ks, &i)
		fmt.Println("array:", i, c.v)
	}
	fmt.Println("keys:", *ks[0], *ks[1], ks[0] == ks[1])

	// Control: a NAMED element type was already lifted, before and after.
	var ns []*named
	for _, c := range []named{{3, "z"}, {4, "w"}} {
		ns = append(ns, &c)
	}
	fmt.Println("named:", ns[0].n, ns[0].s, ns[0] == ns[1])
}
