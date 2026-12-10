// ValueAdapterClosedGeneric guards the VALUE adapter from a non-generic struct to a CLOSED instantiation of a
// generic interface. The adapter is one non-generic class implementing the closed interface, named without the
// argument list (`clock_RealᴠNower : Nower<nint>`), exactly as the pointer adapter is named. Before the cure the
// list stayed in the name on both halves: a dotless argument declared `class clock_RealᴠNower<nint>`, making
// `nint` a type PARAMETER, and a dotted one was cut inside the list (`clock_StampᴠID>`).
//
// Refuse-or-equal: one struct converted to TWO instantiations of one generic interface whose methods do not
// mention T composes one class name twice and fails loudly at CS0102 (see docs/KnownIssues.md), the pointer
// adapter's ruled behaviour. No arm here takes that shape, nor an interface VALUE of a closed generic source
// interface converted to another interface (`var i Nower[int] = getter`), which is a separate known issue.
package main

import (
	"fmt"

	"ValueAdapterClosedGeneric/clock"
	"ValueAdapterClosedGeneric/ifc"
)

type Nower[T any] interface{ Now() T }

// Source shares its simple name with the plain ifc.Source; once the argument list leaves the name, the two
// compose one name, so the foreign one is package-qualified.
type Source[T any] interface{ Now() T }

func main() {
	// A dotless argument (int): the name once carried `<nint>` and declared it as a type parameter.
	var a Nower[int] = clock.Real{N: 1}
	fmt.Println("local, int arg:", a.Now())

	var b ifc.Getter[int] = clock.Real{N: 2}
	fmt.Println("foreign, int arg:", b.Now())

	// A string argument: the reference once spelled Go's `string`, which C# reads as System.String.
	var c Nower[string] = clock.Label{S: "local, string arg"}
	fmt.Println(c.Now())

	var d ifc.Getter[string] = clock.Label{S: "foreign, string arg"}
	fmt.Println(d.Now())

	// A dotted (named, foreign) argument: the last-dot scan once ran inside the list.
	var e Nower[clock.ID] = clock.Stamp{V: 5}
	fmt.Println("local, named arg:", e.Now())

	var f ifc.Getter[clock.ID] = clock.Stamp{V: 6}
	fmt.Println("foreign, named arg:", f.Now())

	// Collision: a local generic Source[int] and the plain ifc.Source from one struct.
	var g Source[int] = clock.Real{N: 7}
	var h ifc.Source = clock.Real{N: 8}
	fmt.Println("collision:", g.Now(), h.Name())
}
