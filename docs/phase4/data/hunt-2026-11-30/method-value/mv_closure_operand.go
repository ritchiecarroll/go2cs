package main

import "fmt"

func useLf(a int, f func() int) func() int {
	return func() int { return a + f() }
}

func main() { fmt.Println(useLf(1, func() int { return 2 })()) }
