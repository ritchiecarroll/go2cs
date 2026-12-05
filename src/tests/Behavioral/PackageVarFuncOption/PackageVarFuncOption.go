// PackageVarFuncOption: the functional-options idiom at package level (x/text secure/precis). A package var of a
// defined func type takes an unnamed func value; Go converts it implicitly, C# by the nil-safe delegate copy, both
// where the var is a static field (Big, Nothing) and where it is a holder class built on its first read (Early,
// IgnoreCase, FoldWidth). The converter test TestAPackageVarOfAFuncTypeConvertsItsFuncValue pins the third form, an
// initializer relocated for init order. A nil func value stays nil.
package main

import "fmt"

type Option func(*options)

type options struct {
	ignoreCase, foldWidth bool
	n                     int
	trace                 []string
}

var early = func(o *options) { o.n++; o.trace = append(o.trace, "early") }

// Its value is declared above it.
var Early Option = early

// Their values are declared below them (secure/precis's shape).
var (
	IgnoreCase Option = ignoreCase
	FoldWidth  Option = foldWidth
)

var (
	ignoreCase = func(o *options) { o.ignoreCase = true; o.trace = append(o.trace, "ignoreCase") }
	foldWidth  = func(o *options) { o.foldWidth = true; o.trace = append(o.trace, "foldWidth") }
)

// A func value returned by a call.
var Big Option = choose([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18})

func choose(steps []int) func(*options) {
	return func(o *options) { o.n += len(steps); o.trace = append(o.trace, "big") }
}

// A nil func value stays nil through the conversion.
var none func(*options)

var Nothing Option = none

// A literal converts natively.
var Literal Option = func(o *options) { o.n *= 2; o.trace = append(o.trace, "literal") }

func apply(opts ...Option) options {
	var o options
	for _, f := range opts {
		if f != nil {
			f(&o)
		}
	}
	return o
}

func main() {
	o := apply(Early, IgnoreCase, FoldWidth, Big, Nothing, Literal)
	fmt.Println(o.ignoreCase, o.foldWidth, o.n, o.trace)
	fmt.Println("Nothing is nil:", Nothing == nil, "Early is nil:", Early == nil)

	// The converted value is the same function: calling it again has the same effect.
	var p options
	IgnoreCase(&p)
	Big(&p)
	fmt.Println(p.ignoreCase, p.n, p.trace)
}
