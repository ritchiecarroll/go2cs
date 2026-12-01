package main

import "fmt"

//go:noinline
func mulAdd(x, y, z float64) float64 { return x*y + z }

func main() { fmt.Println(mulAdd(0.1, 10, -1)) }
