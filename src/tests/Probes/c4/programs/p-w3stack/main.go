package main

import "fmt"

func f(n int) int { if n == 0 { return 0 }; return f(n-1) + 1 }

func main() { fmt.Println(f(1000000)); var g func(int) int; g = func(i int) int { return g(i+1) + 1 }; defer fmt.Println("d"); fmt.Println(g(0)) }
