package main

import "fmt"

type point struct{ x int }

func try(f func()) {
	defer func() { fmt.Println(recover()) }()
	f()
}

func main() {
	x := []int{1, 2, 3}
	k := 7
	try(func() { x[1], x[k] = 4, 5 })
	fmt.Println(x)
	total := 0
	try(func() { total, x[k] = 9, 1 })
	fmt.Println(total)
	var p *point
	try(func() { total, p.x = 10, 1 })
	fmt.Println(total)
	var m map[string]int
	try(func() { total, m["a"] = 11, 1 })
	fmt.Println(total)
	y := []int{1, 2, 3}
	try(func() { y[1] = 4; y[k] = 5 })
	fmt.Println(y)
}
