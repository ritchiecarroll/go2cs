package flags

import "SameNamedPackageAliases/b/util"

// Second converts the bits to the second util package's Kind.
func (b Bools) Second(k util.Kind) util.Kind { return k.Negate() + util.Kind(b) }

// A2 names the second util package's Kind for first.go, which imports the first.
type A2 = util.Kind
