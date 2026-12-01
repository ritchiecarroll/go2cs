// Package util is the second package named util, at another path.
package util

// Kind is a defined integer type of the second util package, a different type from the first.
type Kind int32

// Negate negates k.
func (k Kind) Negate() Kind { return -k }
