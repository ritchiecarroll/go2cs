// ShadowedAssignTargetShapes guards the shadow rename of an assignment TARGET in every statement that assigns through
// one: a select receive into an index (`case s[2] = <-c:`), a range statement that assigns (`for _, s[i] = range x`),
// and a regular `=` whose chain holds an address-of, a receive or a composite literal (`(&r[0]).n = 1`,
// `(<-ch).n = 2`, `[]*rec{p}[0].n = 3`), or whose root is parenthesized (`(s)[i] = 1`, `(*pa)[i] = 2`). Three
// near-misses must NOT take a local's rename: a field named like a shadowed local, a struct-literal key, and a
// package-level root. Each inner variable shadows an outer one of the same name that is in scope,
// so a target left with its raw name compiled and wrote the OUTER variable: a silent wrong bind. The variable
// analysis now walks every such target with one helper whose default arm visits any node kind it has no case for.
// The output is the proof: every write lands in the inner variables and the outer ones keep their values.
// Verified vs Go.
package main

import "fmt"

type rec struct{ n int }

var g = struct{ s []rec }{s: make([]rec, 2)}

func main() {
	s := make([]int, 4)
	i := 0
	r := make([]rec, 4)
	ch := make(chan *rec, 1)
	outerRec := &rec{}
	p := &rec{}
	n := 0
	pa := &[4]int{}
	rp := &rec{}
	rv := rec{}
	{
		s := make([]int, 4)
		i := 1
		c := make(chan int, 2)
		c <- 10
		c <- 20

		select {
		case s[2] = <-c: // a select receive into an index
		}
		select {
		case s[i] = <-c: // a select receive into an index that is itself shadowed
		}
		fmt.Println("select inner:", s, "i:", i)

		for _, s[i] = range []int{7, 8} { // a range that assigns into an index
		}
		for _, s[:4][3] = range []int{9} { // a range that assigns through a slice
		}
		for s[0] = range []int{0, 0, 0} { // a range KEY that assigns into an index
		}
		fmt.Println("range inner:", s)

		r := make([]rec, 4)
		(&r[0]).n = 1         // an address-of in the chain
		*(&r[:4][3]) = rec{5} // a dereference of an address-of through a slice
		(&r[1]).n++           // the control: ++ does not take the assignment walk
		ch := make(chan *rec, 1)
		inner := &rec{}
		ch <- inner
		(<-ch).n = 2 // a receive in the chain
		p := &rec{}
		[]*rec{p}[0].n = 3 // a composite literal in the chain
		fmt.Println("walk inner:", r, inner.n, p.n)

		n := 2
		(&r[n]).n = n           // a local named like the field: the field stays, the local takes the rename
		[]*rec{{n: n}}[0].n = 1 // a struct-literal key named like a shadowed local stays a key
		g.s[i].n = 2            // a package-level root indexed by a shadowed local
		(s)[i] = 1              // a parenthesized root
		pa := &[4]int{}
		(*pa)[i] = 2 // a dereference in parentheses, as `*pa[i]` parses otherwise
		rp := &rec{}
		(*rp).n = 4
		rv := rec{}
		(rv).n = 5
		c <- 30
		select {
		case (s)[i+2] = <-c: // a select receive into a parenthesized root
		}
		for _, (*pa)[i+1] = range []int{6} { // a range into a parenthesized root
		}
		fmt.Println("paren inner:", s, *pa, rp.n, rv.n, "field:", r[n].n, "g:", g.s)
	}
	ch <- outerRec
	fmt.Println("select outer:", s, "i:", i)
	fmt.Println("walk outer:", r, (<-ch).n, p.n)
	fmt.Println("paren outer:", *pa, rp.n, rv.n, n)
}
