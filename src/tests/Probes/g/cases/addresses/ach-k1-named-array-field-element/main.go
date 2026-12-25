// Witness K1: the address of an element of a named array type held in a field (`&r.f[1]`), when the variable is
// boxed: `Ꮡr.at(FieldRefFunc<T, array<TElem>>, 1)` cannot infer TElem from the named array, CS0411.
// Go prints:
//   field 6
//   method 2
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Arr [2]S
type R struct{ f Arr }

func main() {
	r := R{f: Arr{{n: 1}, {n: 1}}}
	p := &r.f[1]
	p.n += 5
	fmt.Println("field", r.f[1].n)

	q := R{f: Arr{{n: 1}, {n: 1}}}
	f := q.f[1].Inc
	f()
	fmt.Println("method", q.f[1].n)
}
