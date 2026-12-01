package main

import "fmt"

func zero[T any]() T { var z T; return z }

func main() {
	fmt.Println(zero[[2]bool](), len(zero[[3]int]()))
}
