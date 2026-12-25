package main

import "fmt"

func main() {
	var s []struct{}
	fmt.Println(s == nil, s[:0] == nil, s[0:0:0] == nil)
	var z [][0]int
	fmt.Println(z[:0] == nil)
	var n []int
	fmt.Println(n[:0] == nil)
}
