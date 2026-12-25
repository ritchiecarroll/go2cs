package main

import "fmt"

type P struct {
	C *struct{ A string }
	D []struct{ A string }
	E struct{ A string }
	F [2]struct{ B int }
}
type Q struct {
	C *struct{ A string }
	D []struct{ A string }
	E struct{ A string }
	F [2]struct{ B int }
}
type G[T any] struct{ In struct{ V T } }
type G2[T any] struct{ In struct{ V T } }
type Tag1 struct {
	In struct {
		X int `json:"x"`
	}
	_ int
}
type Tag2 struct {
	In struct{ X int }
	_  int
}

func more() {
	p := P{}
	p.E.A = "e"
	p.D = append(p.D, struct{ A string }{"d"})
	q := Q(p)
	q.D[0].A, q.E.A = "D", "E"
	fmt.Println(p, q, P(q).E)
	g := G[int]{}
	g.In.V = 3
	fmt.Println(G2[int](g), G[int](G2[int](g)))
	t := Tag1{}
	t.In.X = 5
	fmt.Println(Tag2(t), Tag1(Tag2(t)))
	func() {
		l := struct{ In struct{ X int } }{}
		l.In.X = 6
		type loc struct{ In struct{ X int } }
		m := loc(l)
		m.In.X++
		fmt.Println(l, m, struct{ In struct{ X int } }(m))
	}()
}
