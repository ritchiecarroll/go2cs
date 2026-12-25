package main

import "fmt"

func show(n int) { fmt.Println("show", n) }
func f(p *int)   { defer show(*p); go func(int) {}(*p) }
func main()      { x := 1; f(&x) }
