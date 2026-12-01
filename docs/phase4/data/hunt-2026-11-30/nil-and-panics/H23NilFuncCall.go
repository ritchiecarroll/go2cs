package main

import "fmt"

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	var f func(int) int
	fmt.Println(f == nil)
	fmt.Println(f(1))
}
