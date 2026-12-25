package main

import (
	"fmt"

	"NamedInterfaceField/lib"
)

type Pos int

func (p Pos) Position() int { return int(p) }

type Mark int

func (m Mark) Marked() int { return int(m) }

type Node interface{ Position() int }

type Both interface {
	Position() int
	Marked() int
}

type Leaf struct {
	Pos
	Mark
}

// Chain has an ordinary field named as its interface type. Position comes from Pos, the embedded type.
type Chain struct {
	Pos
	Node Node
}

// Front is Chain with the field first.
type Front struct {
	Node Node
	Pos
}

// Other is Chain with the field under another name.
type Other struct {
	Pos
	Inner Node
}

// Two embeds both types that Both needs.
type Two struct {
	Pos
	Mark
	Both Both
}

type Below struct{ Chain }

// Under has the shape at both levels.
type Under struct {
	Chain
	Node Node
}

type Generic[T any] struct {
	Pos
	Node  Node
	Value T
}

// Foreign is Chain over another package's types.
type Foreign struct {
	lib.Pos
	Node lib.Node
}

// Embeds has a field that IS embedded: Position comes from Node.
type Embeds struct {
	Mark
	Node
}

func show(what string, n Node) { fmt.Println(what, n.Position()) }

func both(what string, b Both) { fmt.Println(what, b.Position(), b.Marked()) }

func main() {
	leaf := &Leaf{18, 81}
	chain := Chain{22, leaf}

	show("value", chain)
	show("pointer", &chain)
	fmt.Println("called", chain.Position(), chain.Node.Position())
	show("field first", Front{leaf, 22})
	show("another name", Other{22, leaf})
	both("two embeds", Two{22, 33, leaf})
	show("one level more", Below{chain})
	show("at both levels", Under{chain, leaf})
	show("generic", Generic[int]{22, leaf, 1})
	show("another package's type", Foreign{22, leaf})
	show("another package's struct", lib.Chain{Pos: 22, Node: leaf})
	both("embedded", Embeds{33, leaf})

	var held any = Generic[string]{22, leaf, ""}
	show("asserted", held.(Node))

	// Not here, because go2cs answers them wrongly (Known issues, "a pointer to a struct"): &Two, &Below and &Under.
}
