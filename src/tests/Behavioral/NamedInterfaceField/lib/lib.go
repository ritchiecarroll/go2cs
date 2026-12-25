// Package lib declares the embedded type and the interface that another package's struct uses.
package lib

type Pos int

func (p Pos) Position() int { return int(p) }

type Node interface{ Position() int }

// Chain has the shape in the package that declares it, for a package that only uses it.
type Chain struct {
	Pos
	Node Node
}
