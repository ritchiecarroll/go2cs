// Package lib lives under a directory named case, a keyword in both Go and C#, in the middle of its import path,
// so the namespace segment it contributes must be escaped as well: namespace KeywordDirectorySegment.@case.
package lib

// Pair holds two words.
type Pair struct {
	First, Second string
}

// Join joins the pair.
func (p Pair) Join() string { return p.First + "-" + p.Second }
