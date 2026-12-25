package main

import "fmt"

type Counts map[string]int
type Nums []int

var counts = Counts{"a": 1}
var nums = Nums{1}

func main() {
	var v any = append([]func(ss ...string) map[string]int{func(ss ...string) map[string]int { return nil }}, func(ss ...string) map[string]int { return counts })
	fmt.Printf("%T\n", v)
}
