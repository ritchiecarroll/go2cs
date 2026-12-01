// Witness: two address-chain shapes that compile at master and fail on the union of the READY tips (CS0103).
// Go prints:
//   paren v 2 x 2
//   defer body 1 after 2
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

// (r).f.Inc() on a pointer receiver, the method called through an addressable value (cell 1303).
type T1 struct{ f S }

func (r *T1) paren() {
	(r).f.Inc()
	fmt.Println("paren v", (r).f.n, "x", r.f.n)
}

// defer of a pointer method on a call result reached through an embedded pointer (cell 5293).
type In struct{ x S }

func (c *In) get() *S { return &c.x }

type Mid struct{ e In }
type Outer struct{ *Mid }

func deferred() {
	var r Outer = Outer{&Mid{e: In{x: S{n: 1}}}}
	defer func() { fmt.Println("after", (*r.e.get()).n) }()
	defer (*r.e.get()).Inc()
	fmt.Print("defer body ", (*r.e.get()).n, " ")
}

func main() {
	x := T1{f: S{n: 1}}
	x.paren()
	deferred()
}
