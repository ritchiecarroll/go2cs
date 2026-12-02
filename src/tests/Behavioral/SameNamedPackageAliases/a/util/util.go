// Package util is the first of two packages named util.
package util

// Kind is a defined integer type of the first util package.
type Kind uint64

// Twice doubles k.
func (k Kind) Twice() Kind { return k * 2 }
