package main

import "fmt"

var a = 1
var _ = func() int { a = 5; return 0 }()
var b = a

func main() { fmt.Println(a, b) }
