package main

import (
	"fmt"

	"NamedInterfaceField/base"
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

type Deeper struct{ Below }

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

type List[T any] struct{ items []T }

func (l List[T]) Position() int { return 22 + len(l.items) }

// GenericList embeds a generic type.
type GenericList[T any] struct {
	List[T]
	Node Node
}

// Foreign is Chain over another package's types.
type Foreign struct {
	lib.Pos
	Node lib.Node
}

type ForeignStruct struct {
	lib.Leaf
	Node lib.Node
}

type ForeignPointer struct {
	*lib.Leaf
	Node lib.Node
}

type ForeignBox struct {
	lib.Box[int]
	Node lib.Node
}

type ForeignPlace struct {
	*base.Place
	Node lib.Node
}

// ForeignChain embeds a struct that has the shape itself.
type ForeignChain struct {
	lib.Chain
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

	both("two embeds, pointer", &Two{22, 33, leaf})
	show("one level more, pointer", &Below{chain})
	show("two levels more, pointer", &Deeper{Below{chain}})
	show("at both levels, pointer", &Under{chain, leaf})
	show("generic, pointer", &Generic[int]{22, leaf, 1})
	show("generic embed", GenericList[int]{List[int]{}, leaf})
	show("generic embed, pointer", &GenericList[int]{List[int]{}, leaf})
	both("embedded, pointer", &Embeds{33, leaf})

	inner := lib.Leaf{Pos: 22}
	show("another package's type, pointer", &Foreign{22, leaf})
	show("another package's struct embedded", ForeignStruct{inner, leaf})
	show("another package's struct embedded, pointer", &ForeignStruct{inner, leaf})
	show("a pointer embedded", ForeignPointer{&inner, leaf})
	show("a pointer embedded, pointer", &ForeignPointer{&inner, leaf})
	show("another package's generic", ForeignBox{lib.Box[int]{}, leaf})
	show("another package's generic, pointer", &ForeignBox{lib.Box[int]{}, leaf})
	show("a pointer method", ForeignPlace{&base.Place{At: 22}, leaf})
	show("a pointer method, pointer", &ForeignPlace{&base.Place{At: 22}, leaf})
	show("another package's shape embedded", ForeignChain{lib.Chain{Pos: 22, Node: leaf}, leaf})
	show("another package's shape embedded, pointer", &ForeignChain{lib.Chain{Pos: 22, Node: leaf}, leaf})

	show("another package's struct, pointer", &lib.Chain{Pos: 22, Node: leaf})
	show("over a third package", lib.Over{Pos: 22, Node: leaf})
	show("over a third package, pointer", &lib.Over{Pos: 22, Node: leaf})
	show("over a third package's pointer", lib.OverPointer{Place: &base.Place{At: 22}, Node: leaf})
	show("over a third package's pointer, pointer", &lib.OverPointer{Place: &base.Place{At: 22}, Node: leaf})
}
