// Package lib holds a sealed interface and a type that meets it.
package lib

import "fmt"

type Sized interface {
	Name() string
	size() int
}

type hidden struct{ k int }

type Deep interface {
	Name() string
	deep(h hidden) hidden
}

type V struct{ N int }

func (v V) Name() string         { return fmt.Sprint("v", v.N) }
func (v V) size() int            { return v.N }
func (v V) deep(h hidden) hidden { return hidden{h.k + v.N} }

func SizeOf(s Sized) int { return s.size() }
func DeepOf(d Deep) int  { return d.deep(hidden{1}).k }
