// ForeignGenericPtrEmbed guards a FOREIGN generic pointer cast to an interface where the package
// declares a LOCAL generic of the same name and arity. Both sync/atomic's Pointer[T] and the local
// Pointer[T] satisfy loader by pointer. The implement generator looked the record's struct up by
// name, and a generic instantiation matched by base name and arity alone, so the foreign
// atomic.Pointer[int] was built as the local Pointer[T]: an open adapter over the local type
// (CS0029), and no atomic_Pointerжloader, the adapter the cast site names (CS0246).
package main

import (
	"fmt"
	"sync/atomic"
)

// Pointer is named like sync/atomic's Pointer and has the same arity.
type Pointer[T any] struct{ v *T }

func (p *Pointer[T]) Load() *T { return p.v }

type loader interface{ Load() *int }

func main() {
	a1, a2 := 3, 4
	var local loader = &Pointer[int]{v: &a1}
	ap := new(atomic.Pointer[int])
	ap.Store(&a2)
	var foreign loader = ap
	fmt.Println("local:", *local.Load(), "foreign:", *foreign.Load())
}
