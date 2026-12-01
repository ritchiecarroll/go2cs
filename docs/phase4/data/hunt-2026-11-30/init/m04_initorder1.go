package main

import "fmt"

var A = f("A", B)
var B = f("B", 1)
var X = f("X", 0)

func f(name string, v int) int { fmt.Println("init", name); return v }

func main() { fmt.Println(A, B, X) }
