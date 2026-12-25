package main

import "fmt"

type Counts map[string]int
type Nums []int

var counts = Counts{"a": 1}
var nums = Nums{1}

func main() {
	var fs []func(ss ...string) map[string]int; fs = append(fs, func(ss ...string) map[string]int { return counts }); v := fs[0]("a")
	fmt.Printf("%T\n", v)
}
