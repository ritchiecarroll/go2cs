// Review probe (control): two instantiations of a generic struct passed to a parameter of an unnamed
// interface type, through the struct's OWN methods: another package's struct, then this package's.
package main

import (
	"fmt"

	"go2cs/P3G7/lib"
)

type local[K comparable, V any] struct{ m map[K]V }

func (l *local[K, V]) Len() int { return len(l.m) }

func lenOf(l interface{ Len() int }) int { return l.Len() }

func main() {
	var a lib.Guarded[string, int]
	var b lib.Guarded[string, int64]
	a.Add("k", 1)
	b.Add("k", 2)
	b.Add("j", 2)
	fmt.Println("01", lenOf(&a), lenOf(&b))
	c := local[string, int]{m: map[string]int{"a": 1}}
	d := local[int, bool]{}
	fmt.Println("02", lenOf(&c), lenOf(&d))
}
