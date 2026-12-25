package main

import "fmt"

type h struct{ a [3]int }

func main() {
	var p *h
	var x any = len(p.a)
	fmt.Printf("%T %v\n", x, x)
	fmt.Printf("%T\n", cap(p.a))
}
