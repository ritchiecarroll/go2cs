package main

import "fmt"

func try(n, c int) {
	defer func() { fmt.Println(recover()) }()
	s := make([]int, n, c)
	fmt.Println(len(s), cap(s))
}

func main() {
	try(5, 3)
	try(0, 0)
	try(0, -1)
}
