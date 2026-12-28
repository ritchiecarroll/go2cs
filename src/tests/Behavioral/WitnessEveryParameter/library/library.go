// Package library: a generic type of a library that never instantiates it.
package library

import (
	"fmt"

	"WitnessEveryParameter/library/lib"
)

type item struct{ n string }

func (i *item) Name() string { return "item " + i.n }

// Run runs it.
func Run() {
	b := lib.New[item, *item](item{"a"})
	fmt.Println(b.Do(), b.Twice(), b.Get().Name())
}
