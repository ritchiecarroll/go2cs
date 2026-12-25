package main

import (
	"fmt"

	"ProbeForeignValOne/vallib"
)

// Control: ONE instantiation of a foreign generic struct, by value, to a foreign interface.

func main() {
	var a vallib.Sized = vallib.Bag[int]{Items: []int{1, 2, 3}}
	fmt.Println("int", a.Len(), a.Describe())
}
