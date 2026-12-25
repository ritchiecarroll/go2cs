// R1 (P4's deep receiver, for its scope): a closure over a local struct calls a pointer method two fields down, or
// binds one as a method value. Go writes the variable; the C# writes a snapshot (runtime) or names an undeclared
// box (C1, CS0103) for the method value inside a closure.
package main

import "fmt"

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

type Mid struct{ in Inner }
type S struct{ mid Mid }

func main() {
	var s S
	call := func() { s.mid.in.Add(1) }
	call()
	fmt.Println("call", s.mid.in.hits) // Go: 1
	var t S
	bound := func() { add := t.mid.in.Add; add(2) }
	bound()
	fmt.Println("method value", t.mid.in.hits) // Go: 2
}
