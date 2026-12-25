package main

import (
	"fmt"

	"P3FB/lib"
)

type Mine lib.Press

type holder struct {
	r lib.Release
	e lib.Event
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func ret(p lib.Press) lib.Release { return lib.Release(p) }

func retE(p *lib.Press) lib.Event { return lib.Event(*p) }

func c1() {
	p := lib.Make(1)
	n := lib.Mutate(lib.Release(p))
	m := lib.Release(p).Mut()
	line(1, n, m, p.Cells, p.Grid)
}

func c2() {
	p := lib.Make(2)
	n := lib.MutateLong(lib.Long(p))
	e := lib.MutateEvent(lib.Event(p))
	line(2, n, e, p.Cells)
}

func c3() {
	p := lib.Make(3)
	r := ret(p)
	r.Cells[0] = 30
	e := retE(&p)
	e.Cells[1] = 31
	p.Cells[2] = 32
	line(3, p.Cells, r.Cells, e.Cells)
}

func c4() {
	p := lib.Make(4)
	h := holder{r: lib.Release(p), e: lib.Event(p)}
	p.Cells[0] = 40
	h.r.Cells[1] = 41
	h.e.Cells[2] = 42
	line(4, p.Cells, h.r.Cells, h.e.Cells)
}

func c5() {
	p := lib.Make(5)
	rs := []lib.Release{lib.Release(p)}
	rs = append(rs, lib.Release(p))
	es := map[string]lib.Event{"e": lib.Event(p)}
	p.Cells[0] = 50
	rs[0].Cells[1] = 51
	rs[1].Grid[1][1] = 52
	line(5, p.Cells, p.Grid, rs[0].Cells, rs[1].Cells, rs[1].Grid, es["e"].Cells)
}

func c6() {
	p := lib.Make(6)
	ch := make(chan lib.Release, 1)
	ch <- lib.Release(p)
	p.Cells[0] = 60
	r := <-ch
	var i any = lib.Long(p)
	p.Cells[1] = 61
	l := i.(lib.Long)
	l.Cells[2] = 62
	line(6, p.Cells, r.Cells, l.Cells, i.(lib.Long).Cells)
}

func c7() {
	p := lib.Make(7)
	f := func() [3]int {
		r := lib.Release(p)
		r.Cells[0] = 70
		return r.Cells
	}
	got := f()
	var r lib.Release
	r = lib.Release(p)
	r.Set(71)
	line(7, got, p.Cells, r.Cells)
}

func c8() {
	x := Mine(lib.Make(8))
	n := lib.Mutate(lib.Release(x))
	r := lib.Release(x)
	x.Cells[0] = 80
	y := Mine(r)
	y.Cells[1] = 81
	e := lib.Event(x)
	x.Cells[2] = 82
	line(8, n, x.Cells, r.Cells, y.Cells, e.Cells)
}

func c9() {
	ps := []lib.Press{lib.Make(9), lib.Make(10)}
	var out []lib.Release
	for _, p := range ps {
		r := lib.Release(p)
		r.Cells[0]++
		out = append(out, r)
	}
	for i := range ps {
		e := lib.Event(ps[i])
		e.Cells[1] = 90
		ps[i].Cells[2] = 91
		out = append(out, lib.Release(lib.Event(lib.Long(ps[i]))))
		_ = e
	}
	line(9, ps[0].Cells, ps[1].Cells, out[0].Cells, out[1].Cells, out[2].Cells, out[3].Cells)
}

func c10() {
	p := lib.Make(11)
	a := [2]lib.Release{lib.Release(p), lib.Release(p)}
	a[0].Cells[0] = 100
	b := a
	b[1].Cells[1] = 101
	q := p
	r1, r2 := lib.Release(p), lib.Long(q)
	r1.Cells[2], r2.Cells[2] = 102, 103
	line(10, p.Cells, q.Cells, a[0].Cells, a[1].Cells, b[1].Cells, r1.Cells, r2.Cells)
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
}
