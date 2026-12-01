package main

import (
	"errors"
	"fmt"
	"os"
)

// package level
var sep, term = "; // ", "end" // literal first
var plainA, plainB = "a", "b"  // a comment; // with the separator inside
var (
	// doc of the pair
	docA, docB int // trailing of the pair
	// doc of the next
	nextA, nextB = 1.5, 2.5
	/* block doc */
	blkA, blkB string /* block trailing */
)

var ErrA, ErrB = errors.New("a"), errors.New("b")
var Exp, unexp int
var fa, fb = func() int { return 1 }, func() int { return 2 }
var oa, ob = os.Stdout, os.Stderr

func pair() (int, error) { return 1, nil }
func val(s string) int   { fmt.Println("val", s); return len(s) }
func three(a, b, c int) int {
	return a + b + c
}

func main() {
	// before
	var a, b = "x; // y", "z" // after a and b
	var c, d int              // zero values
	var (
		e, f = 1, 2 // e and f
		// g alone
		g, h = "g", 'h' // differing heads
	)
	var i, j = val("i"), three(val("a"), val("bb"), val("ccc")) // calls
	var k, l = val("k") + val("kk"), val("l")
	n, err := pair()
	var m, o = n + 1, err
	defer func() {
		var r, s = recover(), "done"
		fmt.Println(r, s, m, o)
	}()
	var p, q = &c, &d
	*p, *q = 5, 6
	var t, u = fa(), fb()
	switch {
	case t < u:
		var v, w = t, u
		fmt.Println(v, w)
	}
	select {
	default:
		var y, z = 1, 2
		fmt.Println(y, z)
	}
	fmt.Println(a, b, c, d, e, f, g, h, i, j, k, l)
	fmt.Println(sep, term, plainA, plainB, docA, docB, nextA, nextB, blkA, blkB, ErrA, ErrB, Exp, unexp, oa != ob)
	var last1, last2 = 1, 2 // the last statement's comment
	_, _ = last1, last2
}
