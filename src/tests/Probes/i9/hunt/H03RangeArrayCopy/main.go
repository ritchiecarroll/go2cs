package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	for i, v := range a {
		a[2] = 100
		fmt.Println(i, v)
	}
	b := [3]int{1, 2, 3}
	for i, v := range &b {
		b[2] = 100
		fmt.Println(i, v)
	}
	c := []int{1, 2, 3}
	for i, v := range c {
		c[2] = 100
		fmt.Println(i, v)
	}
	type P struct{ X int }
	ps := [2]P{{1}, {2}}
	for _, p := range ps {
		p.X = 50
	}
	fmt.Println(ps)
	for i := range ps {
		ps[i].X *= 10
	}
	fmt.Println(ps)
}
