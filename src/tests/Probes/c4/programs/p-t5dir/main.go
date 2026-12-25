package main

import "fmt"

func f[X ~chan int](c X) any { return (<-chan int)(c) }

func main() {
	c := make(chan int, 1)
	fmt.Printf("%T\n", f(c))
}
