package main

import "fmt"

type L []int

func (l L) Sum() (n int) {
	for _, v := range l {
		n += v
	}
	return
}

func main() {
	a := L{1, 2, 3, 4}
	b := a[1:2:3]
	a[1] = 9
	fmt.Println(b[0])
	b[0] = 5
	fmt.Println(a)
	c := append(b, 8)
	c[1] = 7
	fmt.Println(a, len(c))
	fmt.Printf("%T\n", b)
	two := a[1:2]
	a[1] = 11
	fmt.Println(two[0])
	p := []int{1, 2, 3}
	q := p[0:1:2]
	p[0] = 4
	fmt.Println(q[0])
}
