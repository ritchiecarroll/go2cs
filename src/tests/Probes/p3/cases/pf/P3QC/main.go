package main

import (
	"fmt"

	"P3QC/lib"
)

type low struct{ secret int }

type mid struct{ low }

type deeper struct{ mid }

// secret: mid.low's at depth 2; lib's own at depth 2 cannot be said here.
type b2 struct {
	mid
	lib.Def2
}

// secret: deeper.mid.low's at depth 3, below lib's at depth 2.
type b3 struct {
	deeper
	lib.Def2
}

type b4 struct {
	deeper
	lib.Plain
}

type b5 struct {
	deeper
	lib.GDef[string]
}

type b6[T any] struct {
	mid
	lib.GDef[T]
}

func main() {
	v := b2{mid{low{8}}, lib.NewDef2()}
	fmt.Println(1, v.secret, v.Open, v.Name)
	v.secret = 80
	p := &v
	p.secret++
	p.Open += "!"
	fmt.Println(2, v.secret, p.secret, v.mid.low.secret, lib.Secret(v.Def2), p.Open, p.Name)

	w := b3{deeper{mid{low{9}}}, lib.NewDef2()}
	q := &w
	w.secret = 90
	q.secret++
	q.Open += "?"
	fmt.Println(3, w.secret, q.secret, w.deeper.mid.low.secret, lib.Secret(q.Def2), w.Open)

	x := b4{deeper{mid{low{10}}}, lib.NewPlain()}
	r := &x
	x.secret = 100
	r.secret++
	r.Open += "#"
	fmt.Println(4, x.secret, r.secret, x.deeper.mid.low.secret, lib.PlainSecret(&r.Plain), x.Open, r.Name)

	y := b5{deeper{mid{low{11}}}, lib.NewGDef("s")}
	s := &y
	y.secret = 110
	s.secret++
	s.Open += "g"
	s.V += "v"
	fmt.Println(5, y.secret, s.secret, y.deeper.mid.low.secret, lib.GSecret(s.GDef), y.Open, y.V)

	z := b6[int]{mid{low{12}}, lib.NewGDef(3)}
	t := &z
	z.secret = 120
	t.secret++
	t.V++
	fmt.Println(6, z.secret, t.secret, z.mid.low.secret, lib.GSecret(t.GDef), t.Open, z.V)
}
