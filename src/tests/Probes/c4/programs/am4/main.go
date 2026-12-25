package main

import "fmt"

var gm = map[string]int{"a": 1}

func main() {
	for _, gm["k"] = range []int{5, 6} {
	}
	pm := &gm
	fmt.Println(*pm)
}
