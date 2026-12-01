// Witness K2: a pointer method called on a parenthesized addressable operand, `(r).get()`. Go takes `&r`
// implicitly; the C# calls the extension on the value, CS1929.
// Go prints:
//   paren 2
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type C struct{ x S }

func (c *C) get() *S { return &c.x }

func main() {
	r := C{x: S{n: 1}}
	(*(r).get()).Inc()
	fmt.Println("paren", r.x.n)
}
