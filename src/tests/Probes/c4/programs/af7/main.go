package main

import "fmt"

type Counts map[string]int
type Nums []int

var counts = Counts{"a": 1}
var nums = Nums{1}

func main() {
	var v any = append([]func(ss ...string) []int{func(ss ...string) []int { return nums }}, func(ss ...string) []int { return nums })
	fmt.Printf("%T\n", v)
}
