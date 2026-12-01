// KeyedLiteralOmittedEmbed builds struct values with keyed composite literals that leave out an EMBEDDED struct
// holding a fixed-size array, then reads, copies and writes that array.
//
// Go gives an omitted field its zero value, and the zero value of a struct holding a `[2]int` holds two zeros. In C#
// the literal calls the struct's field-wise constructor, and a value embed whose argument is omitted must be built
// as a zero value rather than stored as `default`, whose array has no backing (length 0, and the first index
// panics). Each line prints what the arm reads; the controls (a plain field, a positional literal, `var`) were
// already right.
package main

import (
	"fmt"

	"KeyedLiteralOmittedEmbed/lib"
)

type inner struct {
	V [2]int
}

type embeds struct {
	inner
	N int
}

// deep embeds a struct that embeds the array holder.
type deep struct {
	embeds
	M int
}

// named holds the same struct as a plain field (control).
type named struct {
	in inner
	N  int
}

// direct holds the array itself (control).
type direct struct {
	A [2]int
	N int
}

// foreign embeds another package's array holder.
type foreign struct {
	lib.Inner
	N int
}

type gin[T any] struct {
	V [2]T
}

// gemb embeds an instantiated generic struct; gouter embeds one over its own type parameter.
type gemb struct {
	gin[int]
	N int
}

type gouter[T any] struct {
	gin[T]
	N int
}

// pair is a named array type, embedded by name.
type pair [2]int

type withPair struct {
	pair
	N int
}

// ptrEmbed embeds a pointer: an omitted pointer embed stays nil, as in Go.
type ptrEmbed struct {
	*inner
	N int
}

func main() {
	fmt.Println("embeds:", len(embeds{N: 1}.V), embeds{N: 1}.V)
	fmt.Println("deep:", len(deep{M: 1}.V), deep{M: 1}.V)
	fmt.Println("named:", len(named{N: 1}.in.V))
	fmt.Println("direct:", len(direct{N: 1}.A))
	fmt.Println("positional:", len(embeds{inner{}, 1}.V))
	fmt.Println("foreign:", len(foreign{N: 1}.V), foreign{N: 1}.V)
	fmt.Println("generic:", len(gemb{N: 1}.V), gemb{N: 1}.V)
	fmt.Println("generic outer:", len(gouter[string]{N: 1}.V), gouter[int]{N: 1}.V)
	fmt.Println("named array:", len(withPair{N: 1}.pair), withPair{N: 1}.pair)
	fmt.Println("pointer embed nil:", ptrEmbed{N: 1}.inner == nil)
	fmt.Println("another package's outer:", len(lib.Outer{N: 1}.V), lib.Outer{N: 1}.V)

	sealed := lib.Sealed{N: 1}
	sealed.Set(2, 7)
	fmt.Println("unexported embed through a method:", sealed.Len(), sealed.Array())

	unnamed := struct {
		inner
		N int
	}{N: 1}
	unnamed.V[1] = 3
	fmt.Println("unnamed struct:", len(unnamed.V), unnamed.V)

	x := embeds{N: 1}
	y := x
	y.V[1] = 4
	fmt.Println("copy then write:", x.V, y.V)

	x.V[0] = 7
	fmt.Println("write to the literal's value:", x.V)

	s := []embeds{{N: 1}}
	s[0].V[0] = 5
	fmt.Println("slice element:", s[0].V)

	m := map[int]embeds{1: {N: 2}}
	fmt.Println("map value:", len(m[1].V))

	p := &embeds{N: 3}
	p.V[1] = 6
	fmt.Println("pointer:", p.V)

	var z embeds
	fmt.Println("var:", len(z.V))

	passed := embeds{inner: inner{V: [2]int{8, 9}}, N: 1}
	fmt.Println("passed embed kept:", passed.V)
}
