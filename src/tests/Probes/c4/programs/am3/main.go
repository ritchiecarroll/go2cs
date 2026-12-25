package main

import "fmt"

var gn = 5

func main() {
	var pm *int = &gn
	func() { gn++ }()
	var x, y = &gn, gn
	fmt.Println(*pm, *x, y)
}
