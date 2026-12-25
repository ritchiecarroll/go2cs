package main

import "fmt"

func main() {
	a := [2]int{1, 2}
	s := [][2]int{a, 2: a}
	fmt.Println(s, len(s[1]))
	s[1][0] = 5
	fmt.Println(s)
}
