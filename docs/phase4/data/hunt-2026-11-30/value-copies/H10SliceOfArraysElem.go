package main

import "fmt"

func main() {
	s := [][2]int{{1, 2}, {3, 4}}
	x := s[0]
	x[0] = 9
	fmt.Println(s, x)
	s[1][1] = 0
	fmt.Println(s)
	y := &s[1]
	y[0] = 7
	fmt.Println(s)
	s = append(s, [2]int{5, 6})
	y[1] = 8
	fmt.Println(s[1], *y)
	t := make([][2]int, 1)
	copy(t, s)
	t[0][0] = -1
	fmt.Println(s[0], t[0])
}
