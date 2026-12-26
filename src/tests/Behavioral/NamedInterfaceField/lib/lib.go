// Package lib declares the embedded type and the interface that another package's struct uses.
package lib

import "NamedInterfaceField/base"

type Pos int

func (p Pos) Position() int { return int(p) }

type Node interface{ Position() int }

// Chain has the shape in the package that declares it, for a package that only uses it.
type Chain struct {
	Pos
	Node Node
}

// Over and OverPointer have the shape over a third package's types.
type Over struct {
	base.Pos
	Node Node
}

type OverPointer struct {
	*base.Place
	Node Node
}

type Leaf struct{ Pos }

type Box[T any] struct{ At T }

func (b Box[T]) Position() int { return 22 }
