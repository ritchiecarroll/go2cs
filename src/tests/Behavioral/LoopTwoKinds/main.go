// LoopTwoKinds declares variables of different kinds in one for clause, in a module from before Go 1.22, where the loop
// has ONE variable of each name. A captured or address-taken one is heap-boxed, and C# has no place for its declaration
// inside the clause.
package main

import "fmt"

type node struct {
	next *node
	v    int
}

type pair struct{ a, b int }

func side(name string, v int) int {
	fmt.Println("side", name)
	return v
}

func captured() {
	var fs []func() string
	for x, i := "a", 0; i < 3; i++ {
		fs = append(fs, func() string { return fmt.Sprint(x, i) })
		x += "b"
	}
	for _, f := range fs {
		fmt.Println(f())
	}
}

func onlyOne() {
	var last func() string
	for i, s := 0, "s"; i < 2; i++ {
		last = func() string { return s }
		s += "t"
	}
	// The same names again, in the same function.
	for i, s := 5, "u"; i < 6; i++ {
		prev := last
		last = func() string { return prev() + s }
	}
	fmt.Println(last())
}

func pointers(list *node) {
	var ps []*float64
	for n, s := list, 0.5; n != nil; n, s = n.next, s*2 {
		ps = append(ps, &s)
		*ps[0] += 1
	}
	fmt.Println(*ps[0], ps[0] == ps[1])
}

func three() {
	for a, b, c := 1, "z", 2.5; a < 3; a++ {
		func() { b += "y"; c++ }()
		fmt.Println(a, b, c)
	}
}

func values() {
	arr := [2]int{1, 2}
	for a, p, i := arr, (pair{3, 4}), 0; i < 2; i++ {
		func() { a[i]++; p.a += a[i] }()
		fmt.Println(a, p, i)
	}
	fmt.Println(arr)
}

func interfaces() {
	for e, i := error(nil), 0; i < 2; i++ {
		set := func() { e = fmt.Errorf("e%d", i) }
		fmt.Println(e)
		set()
	}
	for v, i := interface{}(1), 0; i < 2; i++ {
		func() { v = "text" }()
		fmt.Println(v)
	}
}

func shadowed(x string) {
	for x, i := x+"!", 0; i < 2; i++ {
		func() { x += "?" }()
		fmt.Println(x)
	}
	fmt.Println(x)
}

func order() {
	for x, _, i := side("x", 1), side("blank", 2), side("i", 0); i < 1; i++ {
		func() { x++ }()
		fmt.Println(x)
	}
	for i, _ := 0, "unused"; i < 1; i++ {
		fmt.Println("plain", i)
	}
}

func functions() {
	for f, i := func(n int) int { return n + 1 }, 0; i < 2; i++ {
		g := func() int { return f(i) }
		fmt.Println(g())
		f = func(n int) int { return n * 10 }
	}
}

func nested() {
	for i, s := 0, "o"; i < 2; i++ {
		for j, t := 0, s; j < 2; j++ {
			func() { s += t; t += "i" }()
		}
		fmt.Println(s)
	}
}

func main() {
	captured()
	onlyOne()
	pointers(&node{v: 1, next: &node{v: 2}})
	three()
	values()
	interfaces()
	shadowed("x")
	order()
	functions()
	nested()
}
