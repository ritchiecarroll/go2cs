package main

import (
	"fmt"

	"P3F7/lib"
)

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

type svc struct{ name string }

func (s *svc) GetName() string { return s.name }

func main() {
	var a lib.Agg = lib.Funcs[*pod]{}
	fmt.Println(a.Mark())
}
