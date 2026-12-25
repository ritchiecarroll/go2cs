package kit

import "P3QBb/in/P3QBb/kit/deep"

type Item struct{ N int }

func (i Item) Who() string { return "near kit" }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Namer interface{ Who() string }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

var Default = Item{N: len("near")}

const Tag = "near kit tag"

func Make(s string) deep.Thing { return deep.Thing{S: s} }

func Wrap[T any](v T) Box[T] { return Box[T]{V: v} }
