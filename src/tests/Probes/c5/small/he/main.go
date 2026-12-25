package main

import (
	"fmt"

	"example.com/he/lib"
)

type inner struct{ Name string }
type near struct{ inner }
type both struct {
	lib.Far
	near
}
type plugin struct {
	lib.Meta
	lib.MapArgs
}
type low struct {
	Name string
	id   int
}
type deep struct{ low }
type a struct {
	deep
	lib.Def
}
type mid struct{ low }
type b struct {
	mid
	lib.Def
}
type d1 lib.Base
type d2 d1
type md0 struct{ Mark int }
type mdi struct{ md0 }
type md mdi

func (md) Mark() string { return "m" }

type over md

func main() {
	var bo both
	bo.Name = "x"
	fmt.Printf("%+v\n", bo)
	var p plugin
	p.Name = "y"
	fmt.Printf("%+v\n", p)
	q := &a{}
	q.Name = "z"
	fmt.Printf("%+v\n", *q)
	var v b
	v.id = 80
	fmt.Printf("%+v\n", v)
	var d d2
	d.Name = "d"
	fmt.Printf("%+v\n", d)
	t := &struct{ lib.Top }{}
	t.ID = 4
	u := struct{ lib.Pub }{}
	u.ID = 5
	fmt.Printf("%+v %+v\n", *t, u)
	var o over
	o.Mark = 6
	fmt.Println(o.Mark)
}
