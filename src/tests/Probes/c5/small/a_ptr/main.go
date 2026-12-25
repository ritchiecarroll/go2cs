package main

import "fmt"

func main() { x := 1; p := &x; x, a := 2, *p; fmt.Println(x, a) }
