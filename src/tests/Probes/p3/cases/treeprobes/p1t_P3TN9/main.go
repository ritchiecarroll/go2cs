package main

import "fmt"

type Agent interface{ ID() string }

type pod struct{ id string }

func (p *pod) ID() string { return p.id }

type Funcs[T Agent] struct{ v T }

func (f Funcs[T]) Name() string { return f.v.ID() }

type FP = Funcs[*pod]

type Def Funcs[*pod]

func main() {
	f := FP{v: &pod{"a"}}
	fmt.Println(f.Name())
	fmt.Printf("%T %T\n", f, Def{})
}
