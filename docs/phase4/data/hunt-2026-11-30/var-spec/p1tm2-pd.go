package main

import "fmt"

// A comment whose own text holds the separator.
var ga, gb = 1, 2 // note; // more

var gc, gd = "s; // t", "u" // tail; // again

var ge, gf = 1, 2 /* block */

var (
	gg, gh = "a", "b"        // short
	gi, gj = "long; // v", 4 // mixed heads
	gk, gl = ';', "//"       // rune and slashes
)

// Doc above.
var gm, gn, gp = 1, "mid; // m", 2 // three, the middle breaks the run

var gq, gr = `raw
two; // lines`, "after" // raw first

var gs, gt = func() int {
	var x, y = 1, 2 // inner; // one
	return x + y
}(), 5 // outer; // two

var boxed, plain = 3, 4 // boxed; // first

var pb = &boxed

func pair() (int, string) { return 7, "p; // q" }

func main() {
	var a, b = 1, 2           // note; // more
	var c, d = "s; // t", "u" // tail; // again
	var e, f = 1, 2           /* block */
	var (
		g, h = "a", "b"        // short
		i, j = "long; // v", 4 // mixed heads
	)
	var k, l, m = 1, "mid; // m", 2 // three
	var n, o = `raw
two; // lines`, "after" // raw first
	var p, q = func() int {
		var x, y = 1, 2 // inner; // one
		return x + y
	}(), 5 // outer; // two
	var r, s int      // no values; // here
	var t, u = pair() // a call; // two results
	var v, w = 8, 9   // taken; // address
	pv := &v
	*pv += w
	var (
		// lead
		y1, y2 = "//", "; //" // only the separator
		// between
		z1, z2 = "; // ", "; //;" /* tail block */
	)

	fmt.Println(ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl)
	fmt.Println(gm, gn, gp, gq, gr, gs, gt, boxed, plain, *pb)
	fmt.Println(a, b, c, d, e, f, g, h, i, j)
	fmt.Println(k, l, m, n, o, p, q, r, s, t, u, v, w)
	fmt.Println(y1, y2, z1, z2)
}
