package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Setter[T any] interface {
	*T
	Set(string)
}

type Plain[T any] struct{ v T }

type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

// Defined types over an instantiation.
type Over[T any, PT Setter[T]] Plain[T]

type OverBox[T any, PT Setter[T]] Box[T, PT]

func main() {
	var o Over[Label, *Label]
	var ob OverBox[Label, *Label]
	fmt.Printf("%T\n%T\n", o, ob)
	fmt.Printf("%#v\n", o)
}
