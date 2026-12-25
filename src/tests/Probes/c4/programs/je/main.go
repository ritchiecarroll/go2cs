package main

import "example.com/je/lib"

type inner struct {
	lib.Figure
	Area int
	K    int
}
type Outer struct{ *inner }

func main() { println(Outer{}.inner == nil) }
