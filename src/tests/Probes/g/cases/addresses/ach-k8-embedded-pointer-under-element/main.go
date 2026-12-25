// Witness: the address of a field promoted through an embedded pointer, two steps below an element of a local array.
// Nothing else takes the array's address, so it has no box, and the C# names one (CS0103) at 1e78772c53.
package main

import "fmt"

type Base struct{ n int }

type Mid struct{ *Base }

type Item struct{ mid Mid }

type Wrap struct{ Mid }

func local() {
	r := [2]Item{{Mid{&Base{1}}}, {Mid{&Base{2}}}}
	p := &r[1].mid.n
	*p = 7
	fmt.Println("local", r[1].mid.n)
}

func embedded() {
	r := [2]Wrap{{Mid{&Base{1}}}, {Mid{&Base{2}}}}
	p := &r[1].n
	*p = 7
	fmt.Println("embedded", r[1].n)
}

func whole(r [2]Item) {
	p := r[1].mid.Base
	p.n = 9
	fmt.Println("workaround", r[1].mid.n)
}

func main() {
	local()
	embedded()
	whole([2]Item{{Mid{&Base{1}}}, {Mid{&Base{2}}}})
}
