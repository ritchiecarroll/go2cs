package main

import "fmt"

type P struct {
	X int
	A [2]int
}

func main() {
	ch := make(chan P, 2)
	p := P{1, [2]int{1, 2}}
	ch <- p
	p.X = 2
	p.A[0] = 2
	ch <- p
	q := <-ch
	r := <-ch
	fmt.Println(q, r, p)
	ca := make(chan [3]int, 1)
	a := [3]int{1, 2, 3}
	ca <- a
	a[0] = 9
	fmt.Println(<-ca, a)
}
