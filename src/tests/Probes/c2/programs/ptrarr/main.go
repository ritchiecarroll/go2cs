package main

import "fmt"

type node struct {
	keys [2]int
}

type nodes [3]*node

func main() {
	var ns nodes
	ns[1] = &node{keys: [2]int{4, 5}}
	fmt.Println(ns[0] == nil, ns[1].keys)
}
