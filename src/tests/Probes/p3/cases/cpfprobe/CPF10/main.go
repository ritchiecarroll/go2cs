package main

import "fmt"

type Arr *[3]int

func named(p Arr) (n int) {
	for i, v := range p {
		n += i + v
	}
	return
}

func plain(p *[3]int) (n int) {
	for i, v := range p {
		n += i + v
	}
	return
}

func main() {
	a := &[3]int{1, 2, 3}
	fmt.Println(named(a), plain(a))
}
