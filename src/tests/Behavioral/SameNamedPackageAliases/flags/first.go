// Package flags declares methods on a defined non-struct type in two files, each converting it to the Kind of a
// different package named util, so package_info.cs records a conversion to each.
package flags

import "SameNamedPackageAliases/a/util"

// Bools is a set of option bits.
type Bools uint64

// First converts the bits to the first util package's Kind.
func (b Bools) First(k util.Kind) util.Kind { return k.Twice() + util.Kind(b) }

// Mix reaches the second util package through second.go's alias A2 while naming its own util.Kind.
func (b Bools) Mix(x util.Kind, y A2) (util.Kind, A2) { return x + util.Kind(b), y - A2(b) }
