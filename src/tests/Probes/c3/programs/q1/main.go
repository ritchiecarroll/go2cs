package main

import (
	"fmt"
	"q1/geo"
)

type My struct {
	geo.Shape
	extra [2]int
}
type sink struct{ last [2]int }

func (s *sink) Take(a [2]int) [2]int { a[0] = 100; s.last = a; a[1] = 200; return a }

func main() {
	p := geo.Origin
	p.Pts[0].X = 5
	p.Meta.Tags[0] = "t"
	fmt.Println("01", geo.Origin, p, p == geo.Origin)
	q := p.Moved(3)
	fmt.Println("02", p.Pts, q.Pts, p.Priv(), q.Priv())
	t := geo.Table
	t[0][0] = 9
	u := geo.Get()
	u[1][1] = 8
	fmt.Println("03", geo.Table, t, u)
	geo.GetRef()[0][1] = 7
	r := &geo.Table[1]
	r[0] = 6
	fmt.Println("04", geo.Table, geo.Table == t)
	geo.Table = [2][2]int{{1, 1}, {1, 1}}
	fmt.Println("05", *r, &geo.Table[1] == r, geo.GetRef() == &geo.Table)
	s := geo.New("s")
	s2 := *s
	s2.Color[0] = 255
	s2.ID[0] = 1
	s2.Pts[1].Y = 4
	s2.SetPriv(3)
	fmt.Println("06", s.Color, s.ID, s.Pts, s.Priv(), s2.Priv(), s2.Name)
	m := My{Shape: *s}
	m.Pts[2].X = 1
	m.PtsRef()[0].Y = 2
	m2 := m
	m2.PtsRef()[0].Y = 3
	m2.Shape.Poly.Pts[1].X = 33
	m2.extra[1] = 1
	fmt.Println("07", s.Pts, m.Pts, m2.Pts, m.extra, m2.extra)
	fmt.Println("08", m.PtsRef() == &m.Pts, &m.Name == &m.Shape.Poly.Name, &m.W == &s.W, m == m2)
	id := geo.ID{1, 2, 3, 4}
	geo.ByID[id] = [2]int{1, 2}
	id2 := id
	id2.Inc()
	fmt.Println("09", id, id2, geo.ByID[id], geo.ByID[id2], len(geo.ByID))
	v := geo.ByID[id]
	v[0] = 9
	fmt.Println("10", geo.ByID[id])
	a := geo.Anon()
	b := struct{ A, B int }{1, 2}
	fmt.Println("11", a == b, any(a) == any(b))
	b = geo.Anon()
	b.A = 7
	fmt.Println("12", a, b)
	geo.Call(func(z [3]geo.Point) { z[0].X = 50 })
	sk := &sink{}
	x, y := geo.Drive(sk)
	fmt.Println("13", x, y, sk.last)
	ps := []geo.Poly{p, q}
	ps[0], ps[1] = ps[1], ps[0]
	ps[0].Pts[0].X = -1
	fmt.Println("14", ps[0].Pts, ps[1].Pts, p.Pts, q.Pts)
	f := p.Moved
	p.Pts[0].X = 1000
	fmt.Println("15", f(1).Pts)
	pa := map[geo.Poly]int{p: 1}
	p2 := p
	fmt.Println("16", pa[p2], pa[q])
	ch := make(chan geo.Shape, 1)
	ch <- *s
	s.Pts[0].X = 70
	s.ID[1] = 70
	g := <-ch
	fmt.Println("17", g.Pts, g.ID, g.Style == s.Style)
	var e any = *s
	s.Pts[0].X = 71
	h := e.(geo.Shape)
	h.Pts[0].X = 72
	fmt.Println("18", e.(geo.Shape).Pts, h.Pts, s.Pts)
	e2 := struct {
		geo.Point
		n [2]int
	}{geo.Point{1, 2}, [2]int{3, 4}}
	e3 := e2
	e3.X, e3.n[0] = 9, 9
	fmt.Println("19", e2, e3, e2.Point == geo.Point{1, 2})
}
