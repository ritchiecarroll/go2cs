package main

import (
	"PromotedForeignDepth/lib"
	"fmt"
)

// A struct that embeds one struct of another package twice, at two depths and by two names: Go takes the methods of the
// interface below it from the shallower one, and declares each once. Such a struct is not converted to the interface here:
// go2cs-gen refuses that (GO2CS0003), since it cannot see the depth below another package's struct.

type toldAlias = lib.Told

type toldBelow struct{ lib.Told }

type byDefinition struct {
	lib.Retold
	toldBelow
	K int
}

type byAlias struct {
	toldAlias
	toldBelow
	K int
}

type byAliasPointer struct {
	*toldAlias
	toldBelow
	K int
}

type byAliasBelow struct {
	toldBelow
	toldAlias
}

func twoNames() {
	near := lib.Told{Teller: lib.Voice{Text: "near", N: 1}, K: 2}
	far := toldBelow{lib.Told{Teller: lib.Voice{Text: "far", N: 3}, K: 4}}

	d := byDefinition{Retold: lib.Retold(near), toldBelow: far, K: 5}
	a := byAlias{toldAlias: near, toldBelow: far, K: 6}
	p := byAliasPointer{toldAlias: &near, toldBelow: far, K: 7}
	b := byAliasBelow{toldBelow: far, toldAlias: near}

	fmt.Println("two names:", d.Tell(), d.Count(), d.K, a.Tell(), a.Count(), a.K, p.Tell(), p.Count(), p.K, b.Tell(), b.K)

	for _, teller := range []lib.Teller{d.Retold, d.toldBelow, a.toldAlias, p.toldAlias, b.toldBelow} {
		fmt.Println("as an interface:", teller.Tell(), teller.Count())
	}

	tell := byAlias.Tell
	near.Teller = lib.Voice{Text: "changed", N: 8}
	fmt.Println("method values:", tell(a), p.Tell(), (*byAliasPointer).Count(&p))
}
