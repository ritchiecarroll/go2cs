package main

import (
	"fmt"

	"EmbeddedFuncTypePromotion/fnlib"
)

type local struct{}

func (local) Name() string { return "local" }

type both struct {
	local
	fnlib.Named
}

type both2 struct {
	fnlib.Named
	local
}

type bothG struct {
	local
	fnlib.NamedOf[int]
}

type bothMap struct {
	fnlib.Named
	fnlib.NamedMap
}

type one struct{ fnlib.Named }

type under struct {
	fnlib.Deep
	local
}

// Deeper on one side: the shallower one is promoted.
type wrapFunc struct{ fnlib.Named }

type wrapLocal struct{ local }

type funcFirst struct {
	wrapLocal
	fnlib.Named
}

type localFirst struct {
	wrapFunc
	local
}

type deepTie struct {
	wrapLocal
	wrapFunc
}

// A field of the name is as deep as the func type's method.
type hasName struct{ Name string }

type fieldTie struct {
	hasName
	fnlib.Named
}

type fieldDeeper struct {
	fnlib.Named
	inner
}

type inner struct{ hasName }

type ptrTie struct {
	*local
	fnlib.Named
}

type own struct {
	local
	fnlib.Named
}

func (own) Name() string { return "own" }

type tieNamer interface{ Name() string }

func ask(v any) {
	n, ok := v.(tieNamer)
	fmt.Printf("%T %t", v, ok)
	if ok {
		fmt.Print(" ", n.Name())
	}
	fmt.Println()
}

// Go promotes a method only from the shallowest embeds that have the name, and from none when two are equally deep. A func
// type of another package counts as one of them.
func ties() {
	ask(both{})
	ask(&both{})
	ask(both2{})
	ask(bothG{})
	ask(&bothG{})
	ask(bothMap{})
	ask(one{})
	ask(&one{})
	ask(under{})
	ask(own{})
	ask(funcFirst{})
	ask(localFirst{})
	ask(deepTie{})
	ask(fieldTie{})
	ask(&fieldDeeper{})
	ask(ptrTie{local: &local{}})
	fmt.Println(funcFirst{}.Name(), localFirst{}.Name(), fieldDeeper{}.Name(), both{}.local.Name(), both{}.Named.Name())
}
