package main

import "fmt"

func main() {
	var fs []func(xs ...int) int
	fs = append(fs, func(xs ...int) int { return len(xs) })
	fmt.Printf("%T %d\n", fs, fs[0](1, 2))
}
