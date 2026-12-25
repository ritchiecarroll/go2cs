// Package-level constants named true and iota and a variable named nil.
package main

import "fmt"

const true = 1 == 2
const iota = 100

var nil = 7

const (
	A = iota
	B
	C = iota + 1
)

func main() {
	fmt.Println(true, !true, nil, nil+1, iota, A, B, C)
	if true {
		fmt.Println("true branch")
	} else {
		fmt.Println("else branch")
	}
	x := true
	for i := 0; i < 2 && !x; i++ {
		fmt.Println("loop", i, x == false, x || false)
	}
	var p *int
	fmt.Println(p == (*int)(p), nil == 7, fmt.Sprintf("%T %T", true, nil))
}
