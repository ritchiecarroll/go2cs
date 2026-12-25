// Witness K7: the address of an element three arrays deep under an embedded struct (`&r.e[1][1][1]`): the C#
// applies the embedded field's accessor to the wrong box, CS1929.
// Go prints:
//   embed-array3 6
package main

import "fmt"

type S struct{ n int }

type A1 [2]S
type A2 [2]A1
type A3 [2]A2
type E struct{ e A3 }
type R struct{ E }

func main() {
	var r R
	r.e[1][1][1].n = 1
	p := &r.e[1][1][1]
	p.n += 5
	fmt.Println("embed-array3", r.e[1][1][1].n)
}
