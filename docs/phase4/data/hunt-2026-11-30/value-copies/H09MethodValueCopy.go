package main

import "fmt"

type V struct{ X int }

func (v V) Get() int   { return v.X }
func (v *V) PGet() int { return v.X }

func main() {
	v := V{1}
	f := v.Get
	g := v.PGet
	v.X = 2
	fmt.Println(f(), g(), v.Get())
	h := V.Get
	fmt.Println(h(v))
	p := &V{3}
	k := p.Get
	p.X = 4
	fmt.Println(k(), p.Get())
}
