package main

import "fmt"

type One [2]func(args ...int)

func main() {
	var o One
	o[0] = func(args ...int) { fmt.Println(len(args)) }
	o[0](1, 2, 3)
}
