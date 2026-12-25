package main

import (
	"fmt"

	"example.com/ia1/skl"
)

func main() {
	var l skl.List
	l.Add()
	l.Add()
	fmt.Println(l.At(0))
	fmt.Println(l.At(36))
	fmt.Println(skl.Tok())
}
