package main

import "fmt"

type Tree[N any] interface{ Children() []N }
type Node struct{ kids []*Node }

func (n *Node) Children() []*Node { return n.kids }
func Walk[N Tree[N]](n N) int { c := 1; for _, k := range n.Children() { c += Walk(k) }; return c }

func main() { fmt.Println(Walk(&Node{[]*Node{{}, {}}})) }
