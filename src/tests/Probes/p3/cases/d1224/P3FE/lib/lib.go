package lib

import "P3FE/core"

type A core.Base

type B core.Base

func (b B) First() int { return b.Cells[0] }

func NewA(n int) A { return A{N: n, Cells: [3]int{n, n + 1, n + 2}} }

type T1 struct {
	X int `json:"x"`
	Y [2]int
}

type D1 T1

type Emb struct {
	A
	Extra int
}
