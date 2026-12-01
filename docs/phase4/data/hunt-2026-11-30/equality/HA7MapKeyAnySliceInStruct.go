package main

import "fmt"

type S struct{ E any }

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	m := map[any]int{}
	m[S{[]int{}}] = 1
	fmt.Println(len(m))
}
