package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int)        { i.v = v }
func (i *inner) Add(n int) *inner { i.v += n; return i }

type base struct{ inner }

type flat base

type holder struct{ arr [2]flat }

func (d *flat) R2() func(int) { return (*d).inner.Set }

func main() {
	p := &flat{}
	p.R2()(18)
	fmt.Println("R2", p.v)

	hp := &holder{}
	i := 1
	ha := (*hp).arr[i].inner.Set
	ha(19)
	(*hp).arr[1].inner.Add(2)
	fmt.Println("arr", hp.arr[1].v)
}
