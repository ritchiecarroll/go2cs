// ValueAdapterIfaceSourceGeneric guards the interface-sourced adapter whose SOURCE is an instantiation of a generic
// interface (`var i Nower[int] = b` with b an ifc.Getter[int]). When every instantiation of the source satisfies
// the target the same way (the target's arguments are the source's, position by position, or the target is not
// generic), the adapter is ONE generic class over the source's type parameters, `ifc_GetterᴠNower<T> : Nower<T>`,
// and each conversion instantiates it: `ifc_GetterᴠNower<nint>.ᐧFrom(b)`. Any other pair keeps one class per
// conversion, named without the source's argument list (`ifc_GetterᴠIntGetter`). Before the cure the source's
// argument list stayed in the class name on both halves, and a conversion inside a generic function had no adapter.
//
// Refuse-or-equal: two instantiations of one generic source converted to one target by a pair that is not generic
// (only possible when neither satisfies the target for every instantiation) compose one class name twice and fail
// loudly at CS0102 (see docs/KnownIssues.md). No arm here takes that shape.
package main

import (
	"fmt"

	"ValueAdapterIfaceSourceGeneric/clock"
	"ValueAdapterIfaceSourceGeneric/ifc"
)

type Nower[T any] interface{ Get() T }

// LGetter is a LOCAL generic source interface.
type LGetter[T any] interface {
	Get() T
	Name() string
}

type Namer interface{ Name() string }

type IntGetter interface{ Get() int }

// conv converts inside a generic function: the source and the target are open.
func conv[T any](b ifc.Getter[T]) Nower[T] { return b }

func main() {
	var b ifc.Getter[int] = clock.Real{V: 1}
	var s ifc.Getter[string] = clock.Text{S: "two"}
	var d ifc.Getter[clock.ID] = clock.Stamp{V: 3}

	// A foreign generic source to a local generic target, at an int, a string and a named foreign argument.
	var i Nower[int] = b
	var j Nower[string] = s
	var k Nower[clock.ID] = d
	fmt.Println("foreign source:", i.Get(), j.Get(), k.Get())

	// A local generic source.
	var lb LGetter[int] = clock.Real{V: 4}
	var ls LGetter[string] = clock.Text{S: "five"}
	var li Nower[int] = lb
	var lj Nower[string] = ls
	fmt.Println("local source:", li.Get(), lj.Get())

	// A target that is not generic.
	var n1 Namer = b
	var n2 Namer = s
	fmt.Println("plain target:", n1.Name(), n2.Name())

	// A pair that does not hold for every instantiation: Getter[T].Get returns T, IntGetter.Get returns int.
	var g IntGetter = b
	fmt.Println("closed pair:", g.Get())

	// Inside a generic function.
	fmt.Println("generic function:", conv(b).Get(), conv(s).Get())

	// Control: a plain source to a closed generic target.
	var p ifc.Plain = clock.Text{S: "six"}
	var q Nower[string] = p
	fmt.Println("plain source:", q.Get())

	// Back to the source: the value adapter chain hands back the original value.
	if back, ok := i.(ifc.Getter[int]); ok {
		fmt.Println("assert back:", back.Name())
	}

	// A generic target whose type parameter is constrained more than the source's: the one adapter class carries
	// the target's constraint too, at a conversion and inside a generic function.
	var gl ifc.Getter[label] = tagged{}
	var sl Stringed[label] = gl
	fmt.Println("constrained target:", sl.Get().String(), convS(gl).Get().String())
}

// Str and Stringed: Stringed constrains T where ifc.Getter does not.
type Str interface{ String() string }

type Stringed[T Str] interface{ Get() T }

type label string

func (l label) String() string { return "label " + string(l) }

type tagged struct{}

func (tagged) Get() label   { return "x" }
func (tagged) Name() string { return "tagged" }

func convS[T Str](g ifc.Getter[T]) Stringed[T] { return g }
