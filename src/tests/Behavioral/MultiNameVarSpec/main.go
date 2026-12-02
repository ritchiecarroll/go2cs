package main

import "fmt"

// A var spec with several names declares them in one C# declaration when every name's declaration head is the
// same (modifiers, attributes, type and storage); the initializers stay per name. A name whose head differs, a
// heap-boxed or a lazily built one, starts a new declaration.

var c, python, java bool

var i, j int = 1, 2

// A doc comment stays above the declaration.
var first, last = "a", "z" // and a trailing comment stays at its end

var mixed, other = 1, "one"

var counted, boxed int = 3, 4

var addr = &boxed

// A string literal may hold the text of a trailing comment.
var sep, term = "x; // y", "end"

func next() int {
	i++
	return i
}

func main() {
	var x, y int
	var k, l = 3, 4
	var m, n float64 = 1.5, 2.5
	var s, t = 1, "x"
	var u, w = next(), next()
	var captured, plain = 5, 6
	inc := func() { captured++ }
	inc()
	var _, kept = next(), 7
	var p, q, r *int = nil, &k, nil
	var lit, after = "p; // q", "z"

	fmt.Println(c, python, java)
	fmt.Println(i, j, first, last, mixed, other, counted, *addr)
	fmt.Println(x, y, k, l, m, n, s, t, u, w, captured, plain, kept)
	fmt.Println(p == nil, *q, r == nil)
	fmt.Println(sep, term, lit, after)
}
