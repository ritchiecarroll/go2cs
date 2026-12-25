package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 99
	fmt.Println(a, b)
	p := &a
	c := *p
	c[1] = 77
	fmt.Println(a, c, *p)
	var m [2][2]int
	n := m
	n[1][1] = 5
	fmt.Println(m, n)
}
