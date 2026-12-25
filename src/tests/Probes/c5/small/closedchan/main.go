package main

import "fmt"

func main() {
	ch := make(chan [3]int)
	close(ch)
	a := <-ch
	fmt.Println(a, len(a))
	s := [][2]int{2: {1, 1}}
	fmt.Println(s, len(s[0]))
}
