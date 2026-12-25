package main

import "fmt"

type T struct{ A [2]int }

func (t T) Sum() int { return t.A[0] + t.A[1] }

func main() {
	t := T{[2]int{1, 2}}
	p := &t
	d := t.Sum
	t.A[0] = 9
	fmt.Println(d(), p.A)
}
