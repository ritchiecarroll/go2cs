// Package lib holds variables the program reaches through a dot import.
package lib

import (
	"fmt"
	"sync"
)

type Pt struct{ X, Y int }

func (p *Pt) Move(d int)    { p.X += d }
func (p Pt) String() string { return fmt.Sprint("(", p.X, ",", p.Y, ")") }

type Counter int

func (c *Counter) Inc() { *c++ }

type Box struct {
	In  Pt
	Arr [2]int
}

var (
	Count  int
	Where  Pt
	Grid   [3]int
	Hits   Counter
	Names  = []string{"a", "b"}
	Table  = map[string]int{}
	Nested Box
	Mu     sync.Mutex
	Event  string
	Lock   = "lock"
	Params []int
	Object Pt
	Total  float64
)

func Show() string {
	return fmt.Sprint(Count, Where, Grid, Hits, Names, len(Table), Nested, Event, Lock, Params, Object, Total)
}

func Addr() *int { return &Count }
