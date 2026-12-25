package main

import "fmt"

type node struct{ v int }

func plainAddr(p *node) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	x := &p.v
	_ = x
	return "no panic"
}

func main() {
	fmt.Println(plainAddr(nil), plainAddr(&node{}))
}
