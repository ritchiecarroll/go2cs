package main

import "fmt"

func main() {
	var p *[3]int
	fmt.Println(len(p), cap(p))
	n := 0
	for i := range p {
		n += i
	}
	fmt.Println(n)
	for i := range len(p) {
		n += i
	}
	fmt.Println(n)
	defer func() { fmt.Println("recovered:", recover()) }()
	for i, v := range p {
		fmt.Println(i, v)
	}
}
