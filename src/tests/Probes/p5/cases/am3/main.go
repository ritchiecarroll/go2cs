package main

import "fmt"

type I interface{ M(x int) string }

type dog struct{ n int }

func (d dog) M(x int) string { return fmt.Sprint("dog ", d.n, x) }

type A struct {
	I
	n int
}
type E A
type G struct {
	E
	id int
}

func main() {
	g := G{E(A{dog{1}, 1}), 4}
	pg := &g
	fmt.Println(pg.M(2))
	var i I = g
	fmt.Println(i.M(3))
}
