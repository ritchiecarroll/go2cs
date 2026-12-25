// Package lib declares the types of another package.
package lib

type Rec struct {
	V   int
	nil int
}

func (r Rec) Nil() int { return r.nil + r.V }

type Idx map[int]string

type Five [5]int

type Ptrs map[*int]string
