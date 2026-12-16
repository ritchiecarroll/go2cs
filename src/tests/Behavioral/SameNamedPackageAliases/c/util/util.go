// Package util is a third package named util, which flags/third.go imports under an explicit alias beside the first.
package util

// Mode is a defined integer type of the third util package; it declares no Kind.
type Mode int8

// Flip inverts m.
func (m Mode) Flip() Mode { return ^m }
