package main

import "fmt"

type Shape interface {
	Area() int
	Scale(int) int
}

type Areaer interface{ Area() int }

type square struct{ n int }

func (s square) Area() int       { return s.n * s.n }
func (s square) Scale(k int) int { return s.n * k }

type layer struct{ Shape }

func (l *layer) Scale(k int) int { return k }

func Order(l *layer) {
	type Dependency struct {
		*layer
		deps []int
	}
	d := Dependency{l, nil}
	var a Areaer = d
	fmt.Println(a.Area(), d.Scale(2))
}

func main() { Order(&layer{square{7}}) }
