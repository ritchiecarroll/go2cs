// Package base declares types that the structs of two other packages embed.
package base

type Pos int

func (p Pos) Position() int { return int(p) }

// Place has its method on the pointer.
type Place struct{ At int }

func (p *Place) Position() int { return p.At }
