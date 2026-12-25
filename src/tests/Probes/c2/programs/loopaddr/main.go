package main

import "fmt"

type iter struct {
	n    int
	self *iter
}

func (it *iter) next() bool { it.self = it; it.n++; return it.n < 4 }

func start() iter { return iter{} }

func main() {
	for it := start(); it.next(); {
		fmt.Println(it.n)
	}
}
