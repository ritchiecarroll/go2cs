package main

import "fmt"

var gm = map[string]int{"a": 1}

func main() {
	pm := &gm
	func() { gm["b"] = 2 }()
	fmt.Println(*pm)
}
