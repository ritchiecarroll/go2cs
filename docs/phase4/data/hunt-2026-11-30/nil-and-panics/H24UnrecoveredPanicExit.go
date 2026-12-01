package main

import "fmt"

func main() {
	fmt.Println("start")
	var m map[int]int
	m[1] = 1
	fmt.Println("unreached")
}
