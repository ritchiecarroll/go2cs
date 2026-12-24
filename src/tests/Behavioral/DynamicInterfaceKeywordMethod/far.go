package main

import (
	"fmt"

	"go2cs/DynamicInterfaceKeywordMethod/far"
	"go2cs/DynamicInterfaceKeywordMethod/lib"
)

// The interface lies below a type defined over lib's struct, or below a struct of a third package.
type (
	overLibNamed   struct{ *lib.Named }
	overFar        struct{ *far.Far }
	overFarValue   struct{ far.FarValue }
	overFarNamed   struct{ far.FarNamed }
	overFarther    struct{ *far.Farther }
	overFarDefined struct{ *far.FarDefined }
	overTwice      struct{ *overFarther }
	overFarLock    struct{ *far.Far }
	mine           lib.Holds
	overMine       struct{ *mine }

	overFarGeneric[T any] struct {
		*far.Far
		v T
	}
)

// lock is this package's own, not the one lib asks for.
func (overFarLock) lock() string { return "own" }

func behindFar(h *lib.Holds) {
	n, f := lib.Named(*h), far.Far{Holds: h}
	fd := far.FarDefined(f)
	ln, fr, fv, fn := overLibNamed{&n}, overFar{&f}, overFarValue{far.FarValue{Holds: *h}}, overFarNamed{far.FarNamed{Named: &n}}
	ft, de, lo := overFarther{&far.Farther{Far: &f}}, overFarDefined{&fd}, overFarLock{&f}
	tw, ge := overTwice{&ft}, overFarGeneric[int]{&f, 1}
	mi := mine(*h)
	om := overMine{&mi}

	fmt.Println(lib.Use(ln), "|", lib.Use(&ln))
	fmt.Println(lib.Use(fr), "|", lib.Use(&fr))
	fmt.Println(lib.Use(fv), "|", lib.Use(&fv))
	fmt.Println(lib.Use(fn), "|", lib.Use(&fn))
	fmt.Println(lib.Use(ft), "|", lib.Use(&ft))
	fmt.Println(lib.Use(de), "|", lib.Use(&de))
	fmt.Println(lib.Use(tw), "|", lib.Use(&tw))
	fmt.Println(lib.Use(ge), "|", lib.Use(&ge))
	fmt.Println(lib.Use(mi), "|", lib.Use(&mi))
	fmt.Println(lib.Use(om), "|", lib.Use(&om))
	fmt.Println(lib.Use(lo), "|", lib.Use(&lo), "|", lo.lock())

	for i, v := range []any{ln, &ln, fr, &fr, fv, &fv, fn, &fn, ft, &ft, de, &de, tw, &tw, ge, &ge, mi, &mi, om, &om, lo, &lo} {
		fmt.Println(i, lib.Ask(v))
	}
}
