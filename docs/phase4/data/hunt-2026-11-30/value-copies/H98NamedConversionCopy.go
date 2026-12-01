package main

import "fmt"

type A [2]int
type T1 struct{ X [2]int }
type T2 T1

func main() {
	a := A{1, 2}
	b := [2]int(a)
	b[0] = 9
	fmt.Println(a, b)
	c := A(b)
	c[1] = 8
	fmt.Println(b, c)
	t1 := T1{[2]int{1, 2}}
	t2 := T2(t1)
	t2.X[0] = 9
	fmt.Println(t1, t2)
	var i any = A(b)
	b[0] = 0
	fmt.Println(i)
}
