// Witness K5: a pointer receiver of a named array or slice type, dereferenced in parentheses and indexed
// (`(*(r))[1].Inc()`, `(*r)[1].get()`): the receiver is `this ref T`, and the C# reads `.ValueSlot` from it,
// CS1061 (an unparenthesized `r[1].get()` is the CS1061 'at' face).
// Go prints:
//   paren-deref 2
//   index-call 2
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Arr [2]S

func (r *Arr) parenDeref() { (*(r))[1].Inc() }

type C struct{ x S }

func (c *C) get() *S { return &c.x }

type Cs [2]C

func (r *Cs) indexCall() { (*r[1].get()).Inc() }

func main() {
	a := Arr{{n: 1}, {n: 1}}
	a.parenDeref()
	fmt.Println("paren-deref", a[1].n)

	c := Cs{{x: S{n: 1}}, {x: S{n: 1}}}
	c.indexCall()
	fmt.Println("index-call", c[1].x.n)
}
