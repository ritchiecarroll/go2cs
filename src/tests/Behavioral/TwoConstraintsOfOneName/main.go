// Generic functions and types of one package, constrained by the Object of a/api and by the Object of b/api: the helper types
// that stand for a constraint of another package were named from the package's name, and the two shared one name.
package main

import (
	"fmt"

	aapi "TwoConstraintsOfOneName/a/api"
	bapi "TwoConstraintsOfOneName/b/api"
	"TwoConstraintsOfOneName/use"
)

type item struct{ s string }

func (i *item) Namea() string { return "a " + i.s }
func (i *item) Nameb() string { return "b " + i.s }

type val string

func (v val) Namea() string { return "va " + string(v) }
func (v val) Nameb() string { return "vb " + string(v) }

func kindOf[T aapi.Object](list aapi.ListFunc[T]) string  { return list()[0].Namea() }
func kindOf2[T bapi.Object](list bapi.ListFunc[T]) string { return list()[0].Nameb() }

type holdA[T aapi.Object] struct{ x T }
type holdB[T bapi.Object] struct{ x T }

func (h holdA[T]) name() string { return h.x.Namea() }
func (h holdB[T]) name() string { return h.x.Nameb() }

func list[T any](xs ...T) func() []T { return func() []T { return xs } }

func main() {
	i := &item{"x"}
	fmt.Println(kindOf(list(i)), kindOf2(list(i)), kindOf(list(val("v"))), kindOf2(list(val("v"))))
	fmt.Println(holdA[*item]{i}.name(), holdB[*item]{i}.name(), holdA[val]{"h"}.name(), holdB[val]{"h"}.name())
	fmt.Println(use.KindA(list(i)), use.KindB(list(i)))
	fmt.Println(use.Lister[*item]{Items: []*item{i}}.First(), use.ListerB[val]{Items: []val{"l"}}.First(), use.Here())
	an, bn := &aapi.Node{}, &bapi.Node{}
	fmt.Println(kindOf(list(an)), kindOf2(list(an)), kindOf(list(bn)), kindOf2(list(bn)))
	fmt.Println(kindOf(list(aapi.Val{})), kindOf2(list(aapi.Val{})), kindOf(list(bapi.Val{})), kindOf2(list(bapi.Val{})))
	fmt.Println(use.KindA(list(an)), use.KindB(list(bn)))
}
