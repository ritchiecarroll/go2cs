package main

import "fmt"

func f(xs ...int) {
	p := &xs
	*p = append(*p, 9)
	fmt.Println(xs, len(*p))
	func() { xs = append(xs, 1) }()
	fmt.Println(*p)
}

func main() { f(1) }
