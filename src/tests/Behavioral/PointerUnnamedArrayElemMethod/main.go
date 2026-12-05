// Calls pointer-receiver methods on elements of a pointer to an UNNAMED array, `e *[N]T`, in every spelling Go
// allows: `e[i].M()`, `(*e)[i].M()` and the index of a range over e. Each row writes through the method, and the
// caller prints the array afterwards, so a call bound to a copy of the element shows as a stale value.
package main

import (
	"fmt"

	"PointerUnnamedArrayElemMethod/lib"
)

// local is the same-package element type: set needs its receiver box, bump does not.
type local struct{ n int }

func (v *local) set(x *local) *local {
	v.n = x.n
	return v
}

func (v *local) bump(k int) { v.n += k }

func sameDirect(e *[3]local) {
	e[0].set(&local{n: 10})
	(*e)[1].set(&local{n: 11})
	for i := range e {
		if i == 2 {
			e[i].set(&local{n: 12})
		}
	}
	p := e[0].set(&local{n: 20})
	p.bump(5)
}

func sameRef(e *[3]local) {
	e[0].bump(1)
	(*e)[1].bump(2)
	for i := range e {
		e[i].bump(100)
	}
}

func crossDirect(e *[3]lib.Elem) {
	e[0].Set(&lib.Elem{N: 30})
	(*e)[1].Set(&lib.Elem{N: 31})
	for i := range e {
		if i == 2 {
			e[i].Set(&lib.Elem{N: 32})
		}
	}
	p := e[1].Set(&lib.Elem{N: 40})
	p.Bump(7)
}

func crossRef(e *[3]lib.Elem) {
	e[0].Bump(1)
	(*e)[1].Bump(2)
	for i := range e {
		e[i].Bump(100)
	}
}

func main() {
	var a [3]local
	sameDirect(&a)
	fmt.Println("same direct:", a[0].n, a[1].n, a[2].n)
	sameRef(&a)
	fmt.Println("same ref:", a[0].n, a[1].n, a[2].n)

	var b [3]lib.Elem
	crossDirect(&b)
	fmt.Println("cross direct:", b[0].N, b[1].N, b[2].N)
	crossRef(&b)
	fmt.Println("cross ref:", b[0].N, b[1].N, b[2].N)

	lib.Fill(&b, 50)
	fmt.Println("lib fill:", b[0].N, b[1].N, b[2].N)

	pa := &a
	pa[2].set(&local{n: 99})
	fmt.Println("local pointer:", a[2].n)
}
