package main

import "fmt"

var gm = map[string]int{}

func put() { gm["a"] = 1 }

func main() {
	pm := &gm
	(*pm)["b"] = 2
	put()
	clear(gm)
	fmt.Println(gm, *pm)
}
