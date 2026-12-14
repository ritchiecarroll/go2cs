package main

import (
	"fmt"

	autil "AdapterStructSideCollisionSingle/a/util"
	butil "AdapterStructSideCollisionSingle/b/util"
)

// The STRUCT axis alone. Two packages named util declare Kind and Clock, and this package converts
// both packages' types to ONE interface of its own, so the interface side is not a collision while
// the struct side composes util_Kind and util_Clock twice. The value form is the KnownIssues entry
// "Two packages' same-named types, converted to one interface, do not build"; the pointer form is
// its twin. The struct side takes the shortest namespace suffix that separates the members (a_util_
// against b_util_), and the interface side stays bare.

type Shower interface{ Show() string }

type Namer interface{ Name() string }

func showAll(shows ...Shower) {
	for _, s := range shows {
		fmt.Println(s.Show())
	}
}

func main() {
	// The VALUE form.
	showAll(autil.Kind(1), butil.Kind(2))

	// The POINTER form, aliasing: a write through the original reaches the adapter's read.
	ac := &autil.Clock{Ticks: 3}
	bc := &butil.Clock{Ticks: 4}
	var an, bn Namer = ac, bc
	ac.Ticks++
	bc.Ticks++
	fmt.Println(an.Name())
	fmt.Println(bn.Name())
}
