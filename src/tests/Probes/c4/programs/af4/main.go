package main

import "fmt"

type Counts map[string]int
type Nums []int

var counts = Counts{"a": 1}
var nums = Nums{1}

func main() {
	v := append([]func() []int{}, func() []int { return nums })
	fmt.Printf("%T\n", v)
}
