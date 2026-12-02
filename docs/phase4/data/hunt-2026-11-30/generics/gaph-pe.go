package main

import "fmt"

type GI[T any] struct{ v T }

func (g *GI[T]) Set(v T) { g.v = v }

type GE[T any] struct{ e GI[T] }
type GO[T any] struct{ *GE[T] }
type GV[T any] struct{ GE[T] }

func genf[T any](o *GO[T]) *GI[T] { return &o.e }
func (o *GO[T]) m() *T            { return &o.e.v }
func genv[T any](o GO[T], v T) {
	p := &o.e.v
	*p = v
	o.e.Set(v)
}

func main() {
	gs := GO[string]{&GE[string]{}}
	pg := &gs
	p := &gs.e
	p.v = "a"
	p2 := &gs.e.v
	*p2 += "b"
	gv := GV[int]{}
	q := &gv.e
	q.v = 1
	q2 := &gv.e.v
	*q2 += 1
	*genf(pg) = GI[string]{"c"}
	*pg.m() += "d"
	gl := GO[int]{&GE[int]{}}
	l := &gl.e.v
	*l = 5
	gl.e.Set(gl.e.v + 1)
	genv(gl, 9)
	fmt.Println(gs.e.v, gv.e.v, gl.e.v)
}
