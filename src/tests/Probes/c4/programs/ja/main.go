package main

import "example.com/ja/lib"

type inner struct {
	lib.Figure
	K int
}
type Outer struct{ inner }

func (Outer) Area() int { return 1 }

func main() { println(Outer{}.K) }
