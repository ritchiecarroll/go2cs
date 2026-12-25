package main

import "fmt"

type Gen[E any] struct {
	V    E
	Rows []struct{ F6 int }
}

func (g Gen[E]) Row() struct{ F6 int } { return g.Rows[0] }

func Take(f func(*struct{ F5 int }) int) int { return f(&struct{ F5 int }{6}) }

func Pick[E any](e E, r []struct{ F6 int }) int { return r[0].F6 }

func main() {
	local2()
	local3()
	g := Gen[int]{Rows: []struct{ F6 int }{{6}}}
	fmt.Println(g.Rows[0].F6, g.Row(), Pick("a", g.Rows))
	fmt.Println(Take(func(p *struct{ F5 int }) int { return p.F5 }))
}
