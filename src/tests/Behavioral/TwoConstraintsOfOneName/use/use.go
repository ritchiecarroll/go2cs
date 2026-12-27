// Package use has the same two constraints, and main's types come to them.
package use

import (
	aapi "TwoConstraintsOfOneName/a/api"
	bapi "TwoConstraintsOfOneName/b/api"
)

type Lister[T aapi.Object] struct{ Items []T }
type ListerB[T bapi.Object] struct{ Items []T }

func (l Lister[T]) First() string  { return l.Items[0].Namea() }
func (l ListerB[T]) First() string { return l.Items[0].Nameb() }

func KindA[T aapi.Object](list aapi.ListFunc[T]) string {
	return list()[0].Namea()
}
func KindB[T bapi.Object](list bapi.ListFunc[T]) string {
	return list()[0].Nameb()
}

type item struct{ s string }

func (i *item) Namea() string { return "use a " + i.s }
func (i *item) Nameb() string { return "use b " + i.s }

func Here() string {
	i := &item{"i"}
	return KindA(func() []*item { return []*item{i} }) + KindB(func() []*item { return []*item{i} }) + ListerB[*item]{[]*item{i}}.First()
}
