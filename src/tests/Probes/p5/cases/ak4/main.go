package main

import "fmt"

const (
	read = 1 << iota
	write
	rest = 7
)

var a = []string{rest & write: "and", rest ^ write: "xor", rest - write - 1: "minus", rest &^ write + 1: "not", read * 3: "times"}
var b = map[int]string{read | write: "x"}

func main() { fmt.Printf("%q %v\n", a, b) }
