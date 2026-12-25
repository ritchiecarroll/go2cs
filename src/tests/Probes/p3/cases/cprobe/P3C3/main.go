// Review probe: more declarations that meet another package's sealed interface through an embed.
package main

import (
	"fmt"

	"go2cs/P3C3/lib"
	"go2cs/P3C3/mid"
)

// The same names as the other packages' types and interfaces.
type A struct{ lib.V }
type Sized struct{ lib.V }
type V struct{ lib.V }

// Two embeds whose unexported methods have one name and two packages.
type X struct {
	lib.V
	mid.S
}

// A generic embed, and an embed through an alias.
type G struct{ lib.GV[int] }
type GP struct{ *lib.GV[string] }
type AV = lib.V
type ViaAlias struct{ AV }

// Through the middle package, by pointer, three deep.
type D3 struct{ mid.Deep }
type PM struct{ *mid.A }

// The sealed interface itself as the embed.
type Wrap struct{ lib.Sized }
type WrapNamed struct {
	lib.Named
	extra int
}

// Converted as well as declared.
type Both struct{ lib.V }

// Its own method of the interface's exported name.
type Own struct{ lib.V }

func (o *Own) Name() string { return "own " + o.N }

// A field with the method's name.
type Field struct {
	lib.V
	size int
}

func show(name string, value any) {
	fmt.Printf("%-6s%s |%s\n", name, lib.Ask(value), mid.Ask(value))
}

func main() {
	v := lib.V{N: "abc"}
	show("A", A{v})
	show("mA", mid.A{V: v})
	show("Sized", Sized{v})
	show("V", V{v})
	show("X", X{v, mid.S{K: 4}})
	show("*X", &X{v, mid.S{K: 5}})
	show("G", G{lib.GV[int]{Items: []int{1, 2}}})
	show("*G", &G{})
	show("GP", GP{&lib.GV[string]{Items: []string{"a"}}})
	show("alias", ViaAlias{v})
	show("D3", D3{mid.Deep{A: &mid.A{V: v}}})
	show("PM", PM{&mid.A{V: v}})
	show("*PM", &PM{&mid.A{V: v}})
	show("Wrap", Wrap{v})
	show("WrapN", WrapNamed{Named: v})
	show("Both", Both{v})
	show("Own", Own{v})
	show("*Own", &Own{v})
	show("Field", Field{V: v})
	var s lib.Sized = Both{v}
	fmt.Println(lib.Take(s), lib.Take(Both{lib.V{N: "z"}}), lib.Take(A{v}), lib.Take(&X{V: v}))
	x := X{v, mid.S{K: 7}}
	fmt.Println(x.Name(), x.K, x.N)
}
