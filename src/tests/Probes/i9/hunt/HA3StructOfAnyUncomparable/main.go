package main

import "fmt"

type S struct{ E any }

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	x := S{map[int]int{}}
	y := S{map[int]int{}}
	fmt.Println(x == y)
}
