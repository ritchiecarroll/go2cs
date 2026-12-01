package main

import "fmt"

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	m := map[any]int{}
	m[1] = 1
	fmt.Println(len(m))
	k := []int{1}
	m[k] = 2
	fmt.Println("unreached", len(m))
}
