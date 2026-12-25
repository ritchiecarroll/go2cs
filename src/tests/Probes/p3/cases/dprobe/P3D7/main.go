package main

import (
	"fmt"
	. "os"

	"go2cs/P3D7/hub"
	. "go2cs/P3D7/lib"
	q "go2cs/P3D7/lib"
)

type holder struct{ p *int }

func (h holder) String() string { return fmt.Sprint("h", *h.p) }

func addrOf[T any](p *T) *T { return p }

func named() (n *int) {
	n = &Count
	return
}

func shadow(p *int) string {
	Count, k := 30, *p
	return fmt.Sprint(Count, k, *p)
}

func main() {
	p := &Count
	*p = 3
	Count++
	fmt.Println("01", Count, *p, p == &Count, p == Addr(), p == hub.CountAddr(), p == &q.Count)

	w := &Where
	w.X = 4
	Where.Y = 5
	fmt.Println("02", Where, *w, w == hub.WhereAddr())

	x := &Where.X
	*x = 7
	fmt.Println("03", Where.X, *x, x == &Where.X)

	e := &Grid[1]
	*e = 8
	g := Grid[:]
	g[2] = 9
	fmt.Println("04", Grid, *e, g)

	f := Where.Move
	f(10)
	(&Where).Move(1)
	Where.Move(1)
	fmt.Println("05", Where)

	inc := Hits.Inc
	inc()
	Hits.Inc()
	defer func() { fmt.Println("16", Hits, Count) }()
	defer Hits.Inc()
	fmt.Println("06", Hits)

	n := &Nested.In.X
	*n = 11
	a := &Nested.Arr[1]
	*a = 12
	Nested.In.Move(1)
	fmt.Println("07", Nested, *n, *a)

	ps := []*int{&Count, &Count}
	*ps[0]++
	*ps[1]++
	fmt.Println("08", Count, ps[0] == ps[1])

	h := holder{&Count}
	Count = 20
	fmt.Println("09", h, addrOf(&Count) == p, *named())

	func() {
		c := &Count
		*c++
	}()
	hub.Bump()
	fmt.Println("10", Count, *p)

	var k0 int
	Count, k0 = 40, *p
	fmt.Println("18", Count, k0, *p)

	fmt.Println("11", shadow(p))

	{
		Count := 1
		l := &Count
		*l = 2
		fmt.Println("12", Count, *p)
	}

	Mu.Lock()
	ok := Mu.TryLock()
	Mu.Unlock()
	fmt.Println("13", ok, Mu.TryLock())

	ev, lk, pr, ob, tt := &Event, &Lock, &Params, &Object, &Total
	*ev = "go"
	*lk += "ed"
	*pr = append(*pr, 1, 2)
	ob.Y = 6
	*tt = 1.5
	nm := &Names
	*nm = append(*nm, "c")
	tb := &Table
	(*tb)["k"] = 1
	fmt.Println("14", Event, Lock, Params, Object, Total, Names, len(Table))

	ar := &Args
	fmt.Println("15", len(*ar) == len(Args), len(*ar) > 0)
	fmt.Println("17", Show())
}
