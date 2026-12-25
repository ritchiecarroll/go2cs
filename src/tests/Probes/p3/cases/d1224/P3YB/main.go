package main

import "fmt"

type Two struct {
	In  struct{ X int }
	Out struct{ Y string }
	Arr struct{ A [2]int }
}

type Other struct {
	In  struct{ X int }
	Out struct{ Y string }
	Arr struct{ A [2]int }
}

type Third struct {
	In  struct{ X int }
	Out struct{ Y string }
	Arr struct{ A [2]int }
}

type U1 struct {
	in_side struct{ X struct{ deep_er int } }
	_x      struct{ n int }
	x_      struct{ n int }
}

type U2 struct {
	in_side struct{ X struct{ deep_er int } }
	_x      struct{ n int }
	x_      struct{ n int }
}

type Same struct {
	L struct{ N int }
	R struct{ N int }
}

type Same2 struct {
	L struct{ N int }
	R struct{ N int }
}

type G1[T any] struct {
	A struct{ V T }
	B struct{ W []T }
}

type G2[T any] struct {
	A struct{ V T }
	B struct{ W []T }
}

type P1 struct {
	P *struct{ In struct{ S string } }
	Q *struct{ In struct{ S string } }
}

type P2 struct {
	P *struct{ In struct{ S string } }
	Q *struct{ In struct{ S string } }
}

type owner struct{ C struct{ A string } }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func shared(o owner) string {
	v := struct{ C struct{ A string } }(o)
	v.C.A += "+"
	return fmt.Sprint(o, v, owner(v))
}

func main() {
	t := Two{}
	t.In.X, t.Out.Y, t.Arr.A = 3, "o", [2]int{1, 2}
	o := Other(t)
	o.In.X++
	o.Arr.A[0] = 9
	th := Third(o)
	th.Out.Y += "!"
	line(1, t, o, th, Two(th), Other(Two(th)))
	u := U1{}
	u.in_side.X.deep_er, u._x.n, u.x_.n = 4, 5, 6
	s := U2(u)
	s.in_side.X.deep_er++
	s._x.n++
	line(2, u, s, U1(s))
	sm := Same{}
	sm.L.N, sm.R.N = 1, 2
	sm.L = sm.R
	s2 := Same2(sm)
	s2.R.N = 7
	line(3, sm, s2, Same(s2))
	g := G1[int]{}
	g.A.V, g.B.W = 1, []int{2, 3}
	g2 := G2[int](g)
	g2.A.V++
	g2.B.W[0] = 20
	line(4, g, g2, G1[int](g2))
	p := P1{P: &struct{ In struct{ S string } }{}, Q: &struct{ In struct{ S string } }{}}
	p.P.In.S, p.Q.In.S = "p", "q"
	p2 := P2(p)
	p2.P.In.S += "!"
	line(5, *p.P, *p.Q, *p2.P, *p2.Q, p.P == p2.P)
	line(6, shared(owner{C: struct{ A string }{"a"}}))
	pt := (*Other)(&t)
	pt.Out.Y = "ptr"
	line(7, t, *pt)
	w := (struct {
		In  struct{ X int }
		Out struct{ Y string }
		Arr struct{ A [2]int }
	})(t)
	w.Arr.A[1] = 8
	line(8, t, w, Other(w))
}
