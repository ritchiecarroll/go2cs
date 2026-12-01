// R3: a deferred pointer-method call on a value variable that has no heap box (a parameter, a named result, a
// basic-typed local) binds a copy, so the deferred call's write is lost. Go takes &v at the defer statement.
package main

import "fmt"

type Count int

func (c *Count) Inc() { *c += 10 }

type S struct{ n int }

func (s *S) Bump(k int) { s.n += k }

func param(s S) {
	defer func() { fmt.Println("param end", s.n) }() // Go: 4
	defer s.Bump(3)
	fmt.Println("param body", s.n) // Go: 1
}

func result() (s S) {
	s = S{n: 1}
	defer s.Bump(3)
	return // Go returns {4}
}

func local() {
	var c Count = 1
	defer func() { fmt.Println("local end", int(c)) }() // Go: 11
	defer c.Inc()
}

func main() {
	param(S{n: 1})
	fmt.Println("result", result().n)
	local()
}
