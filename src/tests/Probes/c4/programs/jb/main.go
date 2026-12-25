package main

import "example.com/jb/lib"

type Outer struct {
	lib.Figure
	K int
}

func (Outer) Area() int { return 1 }

func main() { println(Outer{}.K) }
