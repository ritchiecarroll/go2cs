package main

import "fmt"

type S struct{ E any }

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	var i, j any = S{[]int{}}, 1
	fmt.Println(i == j)
}
