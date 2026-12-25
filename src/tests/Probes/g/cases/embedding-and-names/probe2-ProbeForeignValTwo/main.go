package main

import (
	"fmt"

	"ProbeForeignValTwo/vallib"
)

// TWO instantiations of one foreign generic struct, by value, to ONE foreign interface.

func main() {
	var a vallib.Sized = vallib.Bag[int]{Items: []int{1, 2, 3}}
	var b vallib.Sized = vallib.Bag[string]{Items: []string{"x"}}
	fmt.Println("int", a.Len(), a.Describe())
	fmt.Println("string", b.Len(), b.Describe())
}
