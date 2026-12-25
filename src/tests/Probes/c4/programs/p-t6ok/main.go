package main

import "fmt"

type Node struct{ kids Nodes }
type Nodes []Node

type WA struct{ b WB }
type WB struct{ kids *Wrap[WA] }
type Wrap[T any] struct{ items []T }
type XA struct{ b XB }
type XB struct{ kids []XA }

type Message struct{ L1 MessageL1 }
type MessageL1 struct{ Messages Messages; N int }
type Messages struct{ List []Message }

type Expected[T any] struct{ Valid bool; Value T }
type Options struct{ Exec Expected[[]string]; Dynamic Expected[bool] }
type Fields struct{ Content Expected[Options] }

type MP struct{ q MQ }
type MQ struct{ m map[string]MP }
type AP struct{ q AQ }
type AQ struct{ m [2]*AP; c chan AP }

func main() {
	n := Node{Nodes{{}, {Nodes{{}}}}}
	fmt.Println(n, len(n.kids[1].kids))
	w := WA{WB{&Wrap[WA]{[]WA{{}, {}}}}}
	fmt.Println(len(w.b.kids.items))
	x := XA{XB{[]XA{{}, {}}}}
	fmt.Println(x)
	y := x
	y.b.kids[0] = XA{XB{[]XA{{}}}}
	fmt.Println(x, y)
	var ms Messages
	ms.List = append(ms.List, Message{MessageL1{N: 4}})
	fmt.Println(ms)
	fmt.Println(Fields{Expected[Options]{true, Options{Exec: Expected[[]string]{Value: []string{"a"}}}}})
	fmt.Println(MP{MQ{map[string]MP{"a": {}}}})
	fmt.Println(AP{}.q.c == nil)
}
