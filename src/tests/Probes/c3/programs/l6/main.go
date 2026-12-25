package main

import "fmt"

var OfFunc = func() []struct{ F8 int } { return []struct{ F8 int }{{8}} }

type Gen[E any] struct {
	V    E
	Rows []struct{ F6 int }
}

func Take(f func(*struct{ F5 int }) int) int { return f(&struct{ F5 int }{6}) }

var OfTake func(func(*struct{ F5 int }) int) int = Take

func main() {
	local()
	local2()
	local3()
	fmt.Println(OfFunc()[0].F8, Gen[int]{Rows: []struct{ F6 int }{{6}}}.Rows[0].F6)
	fmt.Println(OfTake(func(p *struct{ F5 int }) int { return p.F5 }))
}
