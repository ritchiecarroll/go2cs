package main

import "fmt"

type P struct {
	X int
	A [2]int
}

func main() {
	a, b := P{1, [2]int{1, 1}}, P{2, [2]int{2, 2}}
	a, b = b, a
	fmt.Println(a, b)
	arr := [3]int{1, 2, 3}
	arr[0], arr[2] = arr[2], arr[0]
	fmt.Println(arr)
	x := [2]P{a, b}
	x[0], x[1] = x[1], x[0]
	fmt.Println(x)
	i := 0
	s := []int{10, 20, 30}
	i, s[i] = 1, 99
	fmt.Println(i, s)
}
