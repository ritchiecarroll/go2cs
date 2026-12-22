// Unexported declarations over another package's constraint.
package main

import (
	"WitnessConstraintForms/lib"
	"fmt"
)

type tag struct{ s string }

func (t *tag) String() string { return t.s }

func labels[T lib.Stringish](x T) []T {
	fmt.Println(x.String())
	return []T{x}
}

type shelf[T lib.Stringish] struct{ all []T }

func (s *shelf[T]) last() string { return s.all[len(s.all)-1].String() }

func foreignConstraint() {
	s := shelf[*tag]{all: labels(&tag{"q"})}
	fmt.Println(len(s.all), s.last(), lib.Ext(&tag{"e"}))
}
