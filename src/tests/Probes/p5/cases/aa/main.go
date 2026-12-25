package main

import "fmt"

type inner = struct{ X int }

type Outer = struct {
	In inner
	Y  int
}

func main() {
	var o Outer
	o.In.X = 3
	p := &o.In
	p.X++
	fmt.Println(o, *p)
}
