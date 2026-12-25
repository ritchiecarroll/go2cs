package main

import "fmt"

func main() {
	x := [2][2]int{{1, 2}, {3, 4}}
	p := &x
	r := &(*p)[1][0]
	*r = 99
	fmt.Println(x, *r)
}
