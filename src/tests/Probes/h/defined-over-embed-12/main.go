package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type defined base

func star(p *defined) { (*p).Set(5) }

func main() {
	var d defined
	star(&d)
	fmt.Println(d.v)
	q := &d
	(*q).Set(6)
	fmt.Println(d.v)
}
