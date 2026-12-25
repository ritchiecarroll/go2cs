package main

import "fmt"

type K int

func main() {
	const a, b = 0, 2
	const c K = 1
	x := [...]string{a: "a", b: "b"}
	fmt.Println("01", len(x), x)
	y := []int{b: 5}
	fmt.Println("02", y)
	z := map[int]string{a: "a", b: "b"}
	fmt.Println("03", z)
	w := [3]int{a: 1, b: 2}
	fmt.Println("04", w)
	const (
		p = iota
		q
	)
	u := [...]string{p: "p", q: "q"}
	fmt.Println("05", u[p], u[q])
	k := []string{c: "k"}
	fmt.Println("06", k[c])
}
