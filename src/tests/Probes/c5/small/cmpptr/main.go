package main

import "fmt"

type P *int

func main() {
	x := 1
	var p P = &x
	q := &x
	fmt.Println(p == q, q != p, p == &x)
}
