package main

import (
	"fmt"

	"P3PR/lib2"
)

type M13 struct{ id int }

type M23 struct {
	lib2.AD8
	*lib2.AD16
	*M13
}

func NewM23() M23 { return M23{lib2.NewAD8(), lib2.NewAD16(), &M13{13}} }

type M33[T any] struct {
	*M23
	X T
}

func (m *M23) bump() { m.id += 100 }

func main() {
	v := NewM23()
	q := &v
	_ = q.id
	q.id = 9003
	fmt.Println(1, v.id, q.M13.id, lib2.ID8(v.AD8), lib2.ID16(v.AD16), q.V8, q.Kind)
	q.bump()
	q.V8++
	q.Kind += "!"
	fmt.Println(2, v.id, v.V8, v.Kind)
	g := M33[string]{&v, "x"}
	g.id++
	pg := &g
	pg.id += 2
	pg.Kind += "g"
	fmt.Println(3, g.id, pg.id, v.M13.id, g.Kind, pg.V8, g.X)
	ps := []*M23{q}
	ps[0].id = 1
	fmt.Println(4, v.id, lib2.ID8(ps[0].AD8), lib2.ID16(ps[0].AD16))
}
