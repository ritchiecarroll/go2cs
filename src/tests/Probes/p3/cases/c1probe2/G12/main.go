// P3 probe G12: a slice-kind generic type, a method that selects nothing, not instantiated at home.
package main

import "fmt"

type Namer interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func Call[S any, P interface {
	*S
	Namer
}](s *S) string {
	return P(s).Name()
}

type Vals[S any, P interface {
	*S
	Namer
}] []S

func (v Vals[S, P]) Len() int { return len(v) }

func main() { fmt.Println(Call[item](&item{"a"})) }
