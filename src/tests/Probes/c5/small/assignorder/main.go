package main

import "fmt"

func main() {
	x := 1
	f := func() int { return 2 }
	g := func() int { return x * 10 }
	y := 0
	x, y = f(), g()
	fmt.Println(x, y)
	a := []int{0, 0}
	i := 0
	i, a[i] = 1, 5
	fmt.Println(i, a)
}
