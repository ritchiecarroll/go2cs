package main

import "fmt"

func ints[A ~[2]int]() int { a := A{1, 2}; return a[1] }

func main() { fmt.Println("ints:", ints[[2]int]()) }
