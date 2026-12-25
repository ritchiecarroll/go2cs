// Witness K4: the address of an element of an array of arrays held in a package variable or behind a pointer
// receiver (`&g[1][1]`): the C# indexes the box itself, CS0021.
// Go prints:
//   pkgvar 6
//   ptrrecv 6
package main

import "fmt"

type S struct{ n int }

type Row [2]S
type Grid [2]Row

var g Grid = Grid{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}

func (r *Grid) bump() {
	p := &r[1][1]
	p.n += 5
}

func main() {
	p := &g[1][1]
	p.n += 5
	fmt.Println("pkgvar", g[1][1].n)

	x := Grid{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}
	x.bump()
	fmt.Println("ptrrecv", x[1][1].n)
}
