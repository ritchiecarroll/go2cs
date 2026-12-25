package main

import (
	"fmt"

	"example.com/rcd/record"
)

func main() {
	a := record.A{N: 1}
	var b record.A = record.New(2)
	fmt.Println(a, b)
}
