package main

import "example.com/jd/lib"

type inner struct {
	lib.Figure
	Area int
	K    int
}
type Outer struct{ inner }

func main() { println(Outer{}.K) }
