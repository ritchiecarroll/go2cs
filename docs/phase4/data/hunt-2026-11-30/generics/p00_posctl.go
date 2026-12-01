package main

import "fmt"

type A [3]int

func main() {
	var x any = A{1, 2, 3}
	a := x.(A)
	a[0] = 9
	fmt.Println(x.(A)[0], a[0])
}
