package main

import (
	"fmt"
)

type P *[5]int

func main() {
	a := [5]int{1, 2, 3}
	var p P = &a
	for i, v := range p {
		fmt.Print(i, v, " ")
	}
	*p = [5]int{9}
	fmt.Println(a, len(p), p == nil, (*[5]int)(p)[0])
}
