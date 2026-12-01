package main

import "fmt"

var B = trace("B", C*2)

var total = func() int {
	s := 0
	for _, v := range []int{A, B, C} {
		s += v
	}
	fmt.Println("init total", s)
	return s
}()

func init() { fmt.Println("init b.go", total) }
