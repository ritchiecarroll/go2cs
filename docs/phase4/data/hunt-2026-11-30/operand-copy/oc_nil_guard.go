package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

func apply(f func() int) bool { return f() > 0 }

func main() {
	var p *node
	if p != nil && apply(p.Val) {
		fmt.Println("yes")
	} else {
		fmt.Println("no")
	}
	q := &node{1}
	fmt.Println(q == nil || apply(q.Val))
}
