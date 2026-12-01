package main

import "fmt"

type T struct{ n int }

func ok(f func() int, lim int) bool { return f() < lim }

func step(f func()) { f() }

func main() {
	var fs []func() int

	// A1: function body, a literal in the condition reads the variable; the body writes after the capture.
	for t := (T{0}); ok(func() int { return t.n }, 30); t.n++ {
		fs = append(fs, func() int { return t.n })
		t.n += 10
	}
	fmt.Println("A1", fs[0](), fs[1](), fs[2]())

	// A2: the same with an int.
	fs = nil
	for i := 0; ok(func() int { return i }, 30); i++ {
		fs = append(fs, func() int { return i })
		i += 10
	}
	fmt.Println("A2", fs[0](), fs[1](), fs[2]())

	// A3: a literal in the condition only; nothing else captures.
	n := 0
	for i := 0; ok(func() int { return i }, 3); i++ {
		n += i
	}
	fmt.Println("A3", n)

	// A4: a literal in the post writes the variable.
	fs = nil
	for i := 0; i < 3; step(func() { i++ }) {
		fs = append(fs, func() int { return i })
	}
	fmt.Println("A4", fs[0](), fs[1](), fs[2]())

	// A5: a literal in the condition, struct, no write in the body.
	fs = nil
	for t := (T{0}); ok(func() int { return t.n }, 3); t.n++ {
		fs = append(fs, func() int { return t.n })
	}
	fmt.Println("A5", fs[0](), fs[1](), fs[2]())
}
