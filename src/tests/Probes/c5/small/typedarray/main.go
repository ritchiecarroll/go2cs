package main

import "fmt"

type A [2]int
type B A

func main() {
	var p *int
	println(p == nil)
	m := map[string][2]int{}
	k := [2]int{1, 2}
	m["a"] = k
	k[0] = 9
	fmt.Println(m)
	s := make([][2]int, 0, 2)
	t := append(s, k)
	k[1] = 5
	fmt.Println(t)
	c := B{3, 4}
	d := A(c)
	d[0] = 0
	fmt.Println(c, d)
}
