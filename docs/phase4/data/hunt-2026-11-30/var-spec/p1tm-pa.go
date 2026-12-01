package main

import (
	"fmt"
	"strings"
)

type S struct {
	a [2]int
	n int
}

type Pair struct{ x, y int }

// package level: literals that hold the text the post-pass looks for
var sep, term = "; // ", "end"
var lead, tail = "a = b", " tail = 1"
var semi, slash = ';', '/'
var u1, u2 = "http://x; //y", "z" // a trailing comment

var (
	ga, gb = Pair{1, 2}, Pair{3, 4} // first
	gc, gd int
	ge, gf = strings.ToUpper("e"), len("ff")
	gs, gt = S{n: 1}, S{n: 2}
)

var lt, gtr = len(sep) < len(term), len(term) > (len(sep))

func two() (int, int) { return 1, 2 }

func main() {
	var a, b = "x; // y", "z"
	var c, d = "p; //", "+ a +"
	var e, f = `raw; // text`, "g"
	var name, other = " name = 1", " other = 2"
	var h, i = ';', '"'
	var j, k = "say \"hi\"; // there", "k" // note; // again
	fmt.Println(a, b, c, d, e, f, name, other, h, i, j, k)

	var s1, s2 S
	s1.a[0] = 1
	s2 = s1
	s2.a[0] = 2
	var s3, s4 = s1, s1
	s3.a[1] = 7
	fmt.Println(s1, s2, s3, s4)

	var m1, m2 map[string]int
	var p1, p2 *S = &s1, nil
	var f1, f2 func() int
	var i1, i2 any = 1, "x"
	var e1, e2 error
	fmt.Println(m1 == nil, m2 == nil, p1.n, p2 == nil, f1 == nil, f2 == nil, i1, i2, e1, e2)

	x := 10
	{
		var x, y = x + 1, x + 2
		fmt.Println(x, y)
	}
	var l1, l2 = x < 20, x > (5)
	var t1, t2 = two()
	var arr1, arr2 [3]int
	arr1[0] = 1
	var sl1, sl2 = []int{1}, []int{2, 3}
	var ch1, ch2 chan int
	var q1, q2 = Pair{1, 2}, Pair{x: 3}
	var w1, w2 int = 1, 2 /* block */
	fmt.Println(l1, l2, t1, t2, arr1, arr2, sl1, sl2, ch1 == nil, ch2 == nil, q1, q2, w1, w2)

	for n := 0; n < 2; n++ {
		var v1, v2 = n, n * 2
		g := func() int { v1++; return v1 + v2 }
		fmt.Println(g(), v1, v2)
	}
	fn := func() {
		var z1, z2, z3 = 1, 2, "three"
		var z4, z5 float32
		fmt.Println(z1, z2, z3, z4, z5)
	}
	fn()
	var big1, big2 uint64 = 1 << 63, 2
	var out, in = 1, 2
	var r1, r2 = 'a', "b"
	fmt.Println(big1, big2, out, in, r1, r2)
	fmt.Println(sep, term, lead, tail, semi, slash, u1, u2, ga, gb, gc, gd, ge, gf, gs, gt, lt, gtr)
}
