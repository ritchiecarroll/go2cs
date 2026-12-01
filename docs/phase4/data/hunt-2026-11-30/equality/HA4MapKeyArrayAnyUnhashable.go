package main

import "fmt"

type S struct{ E any }

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	m := map[[1]any]int{}
	m[[1]any{func() {}}] = 1
	fmt.Println(len(m))
}
