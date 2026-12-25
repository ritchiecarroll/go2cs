package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	// lead comment
	s[0], s[1] = 7, 8 // trailing comment
	// after
	s[0], s[2] = 1, // one
		2 // two
	fmt.Println(s)
}
