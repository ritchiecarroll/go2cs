package main

import (
	"fmt"
	"reflect"

	"PromotedForeignDepth/lib"
)

// Where two embedded fields tie for a method, a type defined over their struct (`type DefinedTie Twin`) has no such method
// either, and the tie still ties with, or hides, the method of a struct embedded beside it.

type besideTie struct {
	lib.Holder
	lib.DefinedTie
}
type besideAgain struct {
	lib.DefinedTieAgain
	lib.Holder
}
type besideIface struct {
	lib.Holder
	lib.DefinedIfaceTie
}
type besidePointers struct {
	lib.Holder
	lib.DefinedPointers
}
type besideGeneric struct {
	lib.Holder
	*lib.DefinedGeneric
}

// DefinedMethod's own Decode is the shallowest.
type besideMethod struct {
	lib.Holder
	lib.DefinedMethod
}

// DefinedOne promotes one Decode, as deep as Holder's.
type besideOne struct {
	lib.Holder
	lib.DefinedOne
}

// The tie is shallower than Below's Decode, and hides it.
type below struct{ lib.Holder }
type hidden struct {
	below
	lib.DefinedTie
}

// Deeper than Other's Decode, so Other's is promoted.
type under struct{ lib.DefinedTie }
type shallower struct {
	lib.Other
	under
}

// The same with types of this package.
type own struct{ n int }

func (own) Decode() string { return "own" }
func (own) secret() string { return "own secret" }

type mine struct{ n int }

func (mine) Decode() string { return "mine" }
func (mine) secret() string { return "mine secret" }

type both struct {
	own
	mine
}
type definedBoth both
type definedLib lib.Twin
type holdsOwn struct{ own }

type localTie struct {
	holdsOwn
	definedBoth
}
type localLib struct {
	lib.Holder
	definedLib
}
type definedOwn holdsOwn
type localOne struct {
	holdsOwn
	definedOwn
}
type onlyOwn struct{ definedOwn }

// A field of the name ties with a method as deep, or hides a deeper one, through a defined type too.
type fieldTie struct {
	lib.DefinedFields
	own
}
type hiddenFieldTie struct {
	lib.DefinedHidden
	own
}
type fieldTieBelow struct {
	lib.DefinedBelow
	holdsOwn
}
type fieldHides struct {
	lib.DefinedFields
	holdsOwn
}

// own's Decode is shallower than the field.
type methodWins struct {
	lib.DefinedBelow
	own
}

type keeper interface{ secret() string }

func tied(name string, v any) {
	d, ok := v.(lib.Decoder)
	o, only := v.(interface{ Only() string })
	_, keeps := v.(keeper)
	fmt.Print(name, " ", ok, " ", only, " ", keeps, " ", reflect.TypeOf(v).NumMethod())
	if ok {
		fmt.Print(" ", d.Decode())
	}
	if only {
		fmt.Print(" ", o.Only())
	}
	fmt.Println()
}

func definedTies() {
	tied("DefinedTie", lib.DefinedTie{})
	tied("DefinedTieAgain", &lib.DefinedTieAgain{})
	tied("DefinedIfaceTie", lib.DefinedIfaceTie{})
	tied("DefinedMethod", lib.DefinedMethod{})
	tied("besideTie", besideTie{})
	tied("&besideTie", &besideTie{})
	tied("besideAgain", besideAgain{})
	tied("besideIface", besideIface{})
	tied("besidePointers", besidePointers{})
	tied("besideGeneric", besideGeneric{})
	tied("besideMethod", besideMethod{})
	tied("besideOne", besideOne{})
	tied("&besideOne", &besideOne{})
	tied("hidden", hidden{})
	tied("shallower", shallower{})
	tied("definedBoth", definedBoth{})
	tied("definedLib", definedLib{})
	tied("localTie", localTie{})
	tied("localLib", localLib{})
	tied("localOne", localOne{})
	tied("onlyOwn", onlyOwn{})

	tied("fieldTie", fieldTie{})
	tied("&fieldTie", &fieldTie{})
	tied("hiddenFieldTie", hiddenFieldTie{})
	tied("fieldTieBelow", fieldTieBelow{})
	tied("fieldHides", fieldHides{})
	tied("methodWins", methodWins{})
	fmt.Println(fieldTie{}.DefinedFields.Decode, fieldHides{DefinedFields: lib.DefinedFields{Decode: 5}}.Decode)

	type definedHere both
	type here struct {
		holdsOwn
		definedHere
	}
	tied("here", here{})
}
