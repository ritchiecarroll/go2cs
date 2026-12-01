package main

import "fmt"

var C = trace("C", 3)

var D, E = pair()

func pair() (int, int) {
	fmt.Println("init pair")
	return 7, 8
}

var _ = trace("blank", E)

func init() { fmt.Println("init c.go", D, E) }
