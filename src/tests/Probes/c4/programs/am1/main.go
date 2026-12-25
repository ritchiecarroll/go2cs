package main

import "fmt"

var gm = map[string]int{"a": 1}

func main() {
	var pm *map[string]int = &gm
	fmt.Println(*pm)
}
