// Package flags declares methods on a defined non-struct type in two files, each converting it to the Kind of a
// different package named util, so package_info.cs records a conversion to each.
package flags

import "SameNamedPackageAliases/a/util"

// Bools is a set of option bits.
type Bools uint64

// First converts the bits to the first util package's Kind.
func (b Bools) First(k util.Kind) util.Kind { return k.Twice() + util.Kind(b) }
