package main

import "fmt"

type rec struct {
	A [2]int
	S string
}
type duo [2]int
type box struct{ r rec }

type cell[E any] struct {
	V E
	n int
}
type twin[E any] struct {
	V E
	n int
}
type named[E any] cell[E]
type pack[E any] struct {
	a cell[E]
	w [2]E
	s string
}
type out[E any] struct {
	es, es2  []E
	ps, ps2  []cell[E]
	ts       []twin[E]
	ns       []named[E]
	ws       [][2]E
	qs, qs2  []pack[E]
	ses      [][]E
	sps      [][]cell[E]
	ms       []map[int]cell[E]
}

func (p *cell[E]) Set(e E) { p.V = e; p.n++ }
func (p cell[E]) With(e E) cell[E] { p.V = e; p.n += 10; return p }

type cellA struct {
	V [2]int
	n int
}
type twinA struct {
	V [2]int
	n int
}
type namedA cellA
type packA struct {
	a cellA
	w [2][2]int
	s string
}
type outA struct {
	es, es2  [][2]int
	ps, ps2  []cellA
	ts       []twinA
	ns       []namedA
	ws       [][2][2]int
	qs, qs2  []packA
	ses      [][][2]int
	sps      [][]cellA
	ms       []map[int]cellA
}

func (p *cellA) Set(e [2]int) { p.V = e; p.n++ }
func (p cellA) With(e [2]int) cellA { p.V = e; p.n += 10; return p }

type cellR struct {
	V rec
	n int
}
type twinR struct {
	V rec
	n int
}
type namedR cellR
type packR struct {
	a cellR
	w [2]rec
	s string
}
type outR struct {
	es, es2  []rec
	ps, ps2  []cellR
	ts       []twinR
	ns       []namedR
	ws       [][2]rec
	qs, qs2  []packR
	ses      [][]rec
	sps      [][]cellR
	ms       []map[int]cellR
}

func (p *cellR) Set(e rec) { p.V = e; p.n++ }
func (p cellR) With(e rec) cellR { p.V = e; p.n += 10; return p }

func pass[E any](a, b cell[E]) cell[E] { a = b; return a }
func other[E any](a, b cell[E]) cell[E] { c := a; a, b = b, a; _ = b; return c }
func inner[E any](a cell[E]) E { return a.V }
func change[E any](p *cell[E], e E) { p.V = e; p.n += 100 }
func run[E any](name string, v func(int) E, f func(e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E]) {
	for _, c := range []bool{false, true} {
		e1, e2, e3 := v(1), v(2), v(3)
		x, y := cell[E]{V: v(4), n: 1}, cell[E]{V: v(5), n: 2}
		q := pack[E]{a: cell[E]{V: v(6), n: 3}, w: [2]E{v(7), v(8)}, s: "q"}
		w := [2]E{v(9), v(10)}
		sp := []cell[E]{{V: v(11), n: 4}, {V: v(12), n: 5}}
		m := map[int]cell[E]{1: {V: v(13), n: 6}, 2: {V: v(14), n: 7}}
		p := cell[E]{V: v(15), n: 8}
		o := f(e1, e2, e3, x, y, q, w, sp, m, &p, c)
		fmt.Println(name, c, "OUT", o)
		fmt.Println(name, c, "ARGS", e1, e2, e3, x, y, q, w, sp, m, p)
	}
}

func passK[E ~[2]int](a, b cell[E]) cell[E] { a = b; return a }
func otherK[E ~[2]int](a, b cell[E]) cell[E] { c := a; a, b = b, a; _ = b; return c }
func innerK[E ~[2]int](a cell[E]) E { return a.V }
func changeK[E ~[2]int](p *cell[E], e E) { p.V = e; p.n += 100 }
func runK[E ~[2]int](name string, v func(int) E, f func(e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E]) {
	for _, c := range []bool{false, true} {
		e1, e2, e3 := v(1), v(2), v(3)
		x, y := cell[E]{V: v(4), n: 1}, cell[E]{V: v(5), n: 2}
		q := pack[E]{a: cell[E]{V: v(6), n: 3}, w: [2]E{v(7), v(8)}, s: "q"}
		w := [2]E{v(9), v(10)}
		sp := []cell[E]{{V: v(11), n: 4}, {V: v(12), n: 5}}
		m := map[int]cell[E]{1: {V: v(13), n: 6}, 2: {V: v(14), n: 7}}
		p := cell[E]{V: v(15), n: 8}
		o := f(e1, e2, e3, x, y, q, w, sp, m, &p, c)
		fmt.Println(name, c, "OUT", o)
		fmt.Println(name, c, "ARGS", e1, e2, e3, x, y, q, w, sp, m, p)
	}
}

func passA(a, b cellA) cellA { a = b; return a }
func otherA(a, b cellA) cellA { c := a; a, b = b, a; _ = b; return c }
func innerA(a cellA) [2]int { return a.V }
func changeA(p *cellA, e [2]int) { p.V = e; p.n += 100 }
func runA(name string, v func(int) [2]int, f func(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA) {
	for _, c := range []bool{false, true} {
		e1, e2, e3 := v(1), v(2), v(3)
		x, y := cellA{V: v(4), n: 1}, cellA{V: v(5), n: 2}
		q := packA{a: cellA{V: v(6), n: 3}, w: [2][2]int{v(7), v(8)}, s: "q"}
		w := [2][2]int{v(9), v(10)}
		sp := []cellA{{V: v(11), n: 4}, {V: v(12), n: 5}}
		m := map[int]cellA{1: {V: v(13), n: 6}, 2: {V: v(14), n: 7}}
		p := cellA{V: v(15), n: 8}
		o := f(e1, e2, e3, x, y, q, w, sp, m, &p, c)
		fmt.Println(name, c, "OUT", o)
		fmt.Println(name, c, "ARGS", e1, e2, e3, x, y, q, w, sp, m, p)
	}
}

func passR(a, b cellR) cellR { a = b; return a }
func otherR(a, b cellR) cellR { c := a; a, b = b, a; _ = b; return c }
func innerR(a cellR) rec { return a.V }
func changeR(p *cellR, e rec) { p.V = e; p.n += 100 }
func runR(name string, v func(int) rec, f func(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR) {
	for _, c := range []bool{false, true} {
		e1, e2, e3 := v(1), v(2), v(3)
		x, y := cellR{V: v(4), n: 1}, cellR{V: v(5), n: 2}
		q := packR{a: cellR{V: v(6), n: 3}, w: [2]rec{v(7), v(8)}, s: "q"}
		w := [2]rec{v(9), v(10)}
		sp := []cellR{{V: v(11), n: 4}, {V: v(12), n: 5}}
		m := map[int]cellR{1: {V: v(13), n: 6}, 2: {V: v(14), n: 7}}
		p := cellR{V: v(15), n: 8}
		o := f(e1, e2, e3, x, y, q, w, sp, m, &p, c)
		fmt.Println(name, c, "OUT", o)
		fmt.Println(name, c, "ARGS", e1, e2, e3, x, y, q, w, sp, m, p)
	}
}

func f0(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := w
	q.a = q.a.With(w[0])
	e1 = q.a.V
	sp[1] = cellR{V: e3, n: 4}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ws: [][2]rec{w, v1},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f1(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	y = y.With(x.V)
	var v1 = w
	if c {
		e3 = e1
		v2 := v1[0]
		if c {
			e1 = q.a.V
		} else {
			func() {
				sp[1] = q.a
				v3 := [2]rec{e3, x.V}
				v1[0] = e1
				w = v3
			}()
			x.V = sp[0].V
			sp[0].V = (*px).V
			v4 := twinR{V: x.V, n: 0}
			sp[1] = cellR(twinR{V: x.V, n: 1})
			_ = v4
		}
		w[1] = v2
	} else {
		w = v1
	}
	w[1] = innerR(q.a)
	sp[1] = otherR(sp[0], x)
	var v5 rec = e3
	return outR{
		es: []rec{e1, e2, e3, v5},
		ps: []cellR{x, y},
		ws: [][2]rec{w, v1},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f2[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	*px = sp[0]
	e1[0] += 60
	var v1 = q.w
	x = *px
	v1[0] = q.w[0]
	v2 := named[E]{V: q.w[1], n: 2}
	*px = *px
	for _, v3 := range sp {
		sp[0] = q.a
		q.w, w = w, q.w
		v4 := v2
		v1 = w
		v2 = v4
		sp[0] = v3
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v2},
		ws: [][2]E{w, v1},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f3(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	for i0 := 0; i0 < 2; i0++ {
		*px, x = x, *px
		if !c {
			q.w, w = w, q.w
			sp[1] = x
		} else {
			q = q
			q = packR{a: cellR{V: x.V, n: 7}, w: q.w, s: "a"}
		}
	}
	var v2 cellR = q.a
	*px = sp[1]
	q.a = cellR(namedR{V: e3, n: 0})
	x = cellR{V: q.a.V, n: 2}
	q = q
	v3 := map[int]cellR{1: v2, 2: y}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v2},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m, v3},
		ps2: []cellR{*px},
	}
}

func f4[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 cell[E] = y
	if !c {
		q = q
		if !c {
			q.a.V = e2
		}
		e1 = e1
	}
	y = x
	if !c {
		for i1 := 0; i1 < 2; i1++ {
			q = q
			v3 := *px
			e3 = x.V
			v1 = v3
		}
		y.V = y.V
		if !c {
			x.V, q = y.V, q
		}
	} else {
		q = pack[E]{a: x, w: [2]E{y.V, px.V}, s: "c"}
		v4 := twin[E]{V: w[1], n: 5}
		q.w = w
		_ = v4
	}
	if c {
		q.a.V = e2
		*px = cell[E]{V: e1, n: 3}
	} else {
		if !c {
			v1 = y
			q = q
		}
		w, q.w = q.w, w
		q.a.V = x.V
		v5 := w
		sp[1] = cell[E]{V: e1, n: 0}
		q.w = v5
	}
	v6 := q
	for _, v7 := range w {
		x, *px = *px, x
		q, v6 = v6, q
		v1 = *px
		y.V = v7
	}
	if c {
		v6.a.V = e1
		q = q
		v8 := v6
		q.a.V = v6.a.V
		v6 = v8
	} else {
		if c {
			q.a = v1
		}
		sp[1] = q.a
		q = v6
		v9 := v6.w
		q.a = *px
		v6.w = v9
	}
	v10 := []E{v6.a.V, w[1]}
	v11 := v6
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q, v6, v11},
		ses: [][]E{v10},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f5[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = x
	px.V = y.V
	e2 = w[1]
	for i0 := 0; i0 < 2; i0++ {
		*px = cell[E](twin[E]{V: px.V, n: 2})
		y = passK(m[2], y)
		w = w
		v2 := q.w
		y = cell[E](named[E]{V: sp[i0].V, n: 1})
		q.w = v2
	}
	var v3 twin[E] = twin[E](named[E]{V: e1, n: 2})
	if c {
		q = q
	}
	v3 = v3
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f6[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e3 = inner(q.a)
	if c {
		*px = q.a
		for i0 := 0; i0 < 2; i0++ {
			q.w[i0] = e1
			e2 = sp[0].V
			q = q
		}
	} else {
		q = q
	}
	var v2 = twin[E]{V: e2, n: 4}
	v3 := sp[0]
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v3},
		ts: []twin[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f7(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	if c {
		q.w = q.w
		sp[1].V = px.V
		if c {
			e2 = w[1]
		} else {
			x.V = px.V
			q.w = q.w
			y.V = e3
		}
		v1 := twinR{V: e1, n: 6}
		x = x
		_ = v1
	}
	var v2 = []rec{e2, sp[0].V}
	var v3 [2]rec = w
	v4 := twinR{V: e2, n: 3}
	v5 := v4
	q.a = y
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ts: []twinR{v4, v5},
		ws: [][2]rec{w, v3},
		qs: []packR{q},
		ses: [][]rec{v2},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f8(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	q = q
	v1 := []cellA{x, sp[0]}
	v2 := cellA{V: e2, n: 2}
	y = cellA(namedA{V: px.V, n: 0})
	v3 := cellA{V: e2, n: 6}
	x.V, e2 = e2, x.V
	sp[0].V[0] = 95
	for i3 := 0; i3 < 2; i3++ {
		sp[0] = y
		y = v1[i3]
		v5 := cellA(namedA{V: v3.V, n: 7})
		if !c {
			y.V[i3] += 40
			sp[i3].V = v1[0].V
			w = q.w
		}
		v1[0] = v5
	}
	var v6 [2][2]int = w
	if c {
		q.a = v2
		e2 = px.V
	} else {
		e2[0] += 77
	}
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v2, v3},
		ws: [][2][2]int{w, v6},
		qs: []packA{q},
		sps: [][]cellA{sp, v1},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f9[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w = w
	q = q
	for _, v1 := range sp {
		w = w
		q = pack[E]{a: x, w: q.w, s: "a"}
		v1 = q.a
		q.a = v1
	}
	v2 := sp[0]
	for _, v3 := range sp {
		if !c {
			sp[1] = m[2]
			w = q.w
			v3 = y
		} else {
			q.w = [2]E{sp[1].V, x.V}
		}
		e2, px.V = px.V, e2
		v3, sp[1] = sp[1], v3
		v4 := [2]E{sp[0].V, q.a.V}
		for _, v5 := range sp {
			v2.V = e2
			q.a = v3
			*px = v5
			*px = v5
		}
		w = v4
		*px = v3
	}
	sp[0] = v2
	v6 := []E{px.V, q.w[1]}
	q.w, w = w, q.w
	v7 := m[1]
	v8 := []cell[E]{cell[E]{V: v7.V, n: 2}, cell[E]{V: e2, n: 4}}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2, v7},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v6},
		sps: [][]cell[E]{sp, v8},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f10(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := namedA{V: sp[0].V, n: 1}
	v2 := q
	v3 := m[2]
	if c {
		e3 = q.w[0]
		v2 = packA{a: cellA{V: v2.w[0], n: 5}, w: v2.w, s: "c"}
		v4 := twinA{V: sp[0].V, n: 8}
		v1.V = q.w[0]
		_ = v4
	} else {
		x.V[0] = 53
		e1[0] += 26
		*px = x
	}
	e2 = x.V
	sp[1].V = w[0]
	v2 = v2
	q.w = w
	v5 := x
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v3, v5},
		ns: []namedA{v1},
		ws: [][2][2]int{w},
		qs: []packA{q, v2},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f11[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = cell[E](twin[E]{V: q.a.V, n: 5})
	q.w = w
	q.w, w = w, q.w
	v1 = cell[E]{V: px.V, n: 5}
	var v2 E = y.V
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f12(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	for i0 := 0; i0 < 2; i0++ {
		sp[i0], q.a = q.a, sp[i0]
		v2 := q.w[0]
		for _, v3 := range sp {
			y, q.a.V = *px, sp[i0].V
			q.a = cellR{V: sp[i0].V, n: 0}
			q.w[i0] = x.V
			v4 := e2
			v3 = cellR(namedR{V: q.w[i0], n: 8})
			y.V = v4
			sp[i0] = v3
		}
		e2 = v2
	}
	q.w[0] = px.V
	for i4 := 0; i4 < 2; i4++ {
		for i5 := 0; i5 < 2; i5++ {
			q = q
			sp[i4] = *px
			y = sp[i4]
		}
		q.a.V = e2
		w = q.w
		v7 := twinR{V: e3, n: 0}
		y = cellR(namedR{V: y.V, n: 6})
		_ = v7
	}
	var v8 = e1
	v9 := sp[1]
	v10 := namedR{V: w[0], n: 6}
	if !c {
		w[1] = sp[0].V
		x = cellR(twinR{V: e1, n: 7})
	}
	return outR{
		es: []rec{e1, e2, e3, v8},
		ps: []cellR{x, y, v9},
		ns: []namedR{v10},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f13[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = *px
	for i1 := 0; i1 < 2; i1++ {
		q = pack[E]{a: *px, w: w, s: "c"}
	}
	v3 := q
	v3, w = v3, v3.w
	x.V, e2 = e2, x.V
	*px = y
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q, v3},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f14[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = sp[0]
	x.V[1] = 72
	for _, v2 := range w {
		v2 = w[0]
		*px, x = x, *px
		v3 := named[E]{V: q.w[0], n: 4}
		e3[0] += 77
		_ = v3
		e3 = v2
	}
	v4 := x
	*px, v4 = v4, *px
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f15[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e1, px.V = px.V, e1
	if c {
		q.a = x
		for _, v1 := range sp {
			*px = v1
			sp[0] = v1
		}
		v2 := *px
		q.a = *px
		q.a = v2
	}
	v3 := q.w
	v4 := twin[E](cell[E]{V: x.V, n: 0})
	q = pack[E]{a: y, w: w, s: "b"}
	if c {
		if !c {
			x = q.a
			v3[1] = v4.V
			y = sp[0]
		}
		q = pack[E]{a: y, w: v3, s: "c"}
		if c {
			q = q
			v3[0] = x.V
		} else {
			*px = sp[1]
			v5 := sp[0]
			e3 = w[1]
			y = v5
		}
		v6 := *px
		x.V = px.V
		y = v6
	} else {
		y = y
		for _, v7 := range sp {
			x, v7 = v7, x
			y = v7
		}
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v4},
		ws: [][2]E{w, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f16[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w = q.w
	if c {
		if !c {
			q.a, *px = *px, q.a
			*px = cell[E](named[E]{V: px.V, n: 8})
			q.w = [2]E{px.V, e2}
			v1 := named[E]{V: sp[0].V, n: 8}
			q = q
			_ = v1
		} else {
			sp[1] = q.a
			px.V = q.w[1]
			changeK(&q.a, e3)
		}
		y = m[1]
		e2 = q.a.V
	}
	v2 := twin[E]{V: x.V, n: 6}
	var v3 = q.a.V
	for i3 := 0; i3 < 2; i3++ {
		sp[1] = cell[E](v2)
		v5 := px.V
		x = *px
		v3 = v5
	}
	v2 = v2
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f17(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := [2][2]int{e3, x.V}
	func() {
		func() {
			e2 = (*px).V
			*px = x
		}()
	}()
	for i1 := 0; i1 < 2; i1++ {
		for i2 := 0; i2 < 2; i2++ {
			q.a.Set(w[i1])
		}
		if c {
			q.a.Set(q.a.V)
		}
		*px = m[2]
		v4 := twinA(m[1])
		q.w[i1][i1] = 78
		_ = v4
	}
	v5 := namedA{V: q.w[0], n: 7}
	v6 := v1[0]
	v7 := twinA(namedA(q.a))
	v8 := innerA(sp[1])
	v9 := innerA(y)
	return outA{
		es: [][2]int{e1, e2, e3, v6, v8, v9},
		ps: []cellA{x, y},
		ts: []twinA{v7},
		ns: []namedA{v5},
		ws: [][2][2]int{w, v1},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f18[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = twin[E]{V: px.V, n: 7}
	v2 := map[int]cell[E]{1: cell[E](named[E]{V: v1.V, n: 5}), 2: cell[E](v1)}
	var v3 E = sp[0].V
	v4 := *px
	v5 := sp[0].V
	x = v4
	v1 = v1
	return out[E]{
		es: []E{e1, e2, e3, v3, v5},
		ps: []cell[E]{x, y, v4},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v2},
		ps2: []cell[E]{*px},
	}
}

func f19(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	x = q.a
	v1 := namedA{V: e2, n: 3}
	v2 := y.V
	*px = sp[0]
	q = q
	*px = m[1]
	return outA{
		es: [][2]int{e1, e2, e3, v2},
		ps: []cellA{x, y},
		ns: []namedA{v1},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f20(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	for i0 := 0; i0 < 2; i0++ {
		q.w = w
		for _, v2 := range sp {
			e1 = e3
			q = q
			x = v2
		}
		v3 := sp[0]
		px.V = sp[i0].V
		q.a = v3
	}
	for i3 := 0; i3 < 2; i3++ {
		q = q
		e3 = w[i3]
		x.V = e1
		v5 := namedR{V: px.V, n: 6}
		if c {
			w = q.w
			w = q.w
			changeR(&y, y.V)
		}
		_ = v5
	}
	for i5 := 0; i5 < 2; i5++ {
		sp[0] = sp[i5]
		x = sp[i5]
	}
	v7 := q.a.V
	func() {
		func() {
			x.Set(sp[1].V)
		}()
		func() {
			y = q.a
			w = q.w
			func() {
				sp[0] = q.a
				v7 = e2
				v8 := namedR{V: x.V, n: 3}
				e1 = innerR(q.a)
				_ = v8
			}()
		}()
	}()
	v9 := q
	v10 := v9.w
	q = v9
	v11 := q.a
	v12 := cellR(namedR(sp[1]))
	return outR{
		es: []rec{e1, e2, e3, v7},
		ps: []cellR{x, y, v11, v12},
		ws: [][2]rec{w, v10},
		qs: []packR{q, v9},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f21[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = sp[1]
	if c {
		q.a.V = w[0]
		v1 := y
		if c {
			w = q.w
			v2 := w
			x.V, px.V = px.V, x.V
			q.w = v2
		}
		q.a = v1
	}
	x = m[2]
	y.V = e1
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f22[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 E = e3
	e1 = q.w[0]
	px.V = e2
	sp[1] = cell[E](named[E](twin[E]{V: w[1], n: 2}))
	v2 := &q.a
	e2 = v1
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px, *v2},
	}
}

func f23[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := pack[E]{a: sp[1], w: w, s: "a"}
	w = w
	q.a, y.V = cell[E](twin[E](v1.a)), e2
	v2 := m[1]
	e2 = v1.w[0]
	for i2 := 0; i2 < 2; i2++ {
		e1 = v1.w[1]
		q = q
		v4 := twin[E]{V: v1.w[i2], n: 8}
		q.w = v1.w
		_ = v4
	}
	if !c {
		v1.a = cell[E]{V: sp[0].V, n: 6}
		q.a = v1.a
		x.V = v2.V
	}
	*px = cell[E]{V: sp[0].V, n: 1}
	v5 := cell[E](named[E]{V: w[1], n: 1})
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q, v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f24[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e2 = inner(sp[1])
	v1 := q.w
	if c {
		q = pack[E]{a: *px, w: [2]E{e2, x.V}, s: "c"}
		y = m[2]
	} else {
		for _, v2 := range v1 {
			func() {
				e1, q.w[0] = q.w[0], e1
				v1 = v1
			}()
			v1 = q.w
			e3 = v2
			e1 = v2
		}
		y = q.a
	}
	sp[1] = cell[E](twin[E](named[E]{V: px.V, n: 7}))
	w = w
	v3 := pack[E]{a: m[1], w: w, s: "c"}
	v4 := w
	e3 = x.V
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v1, v4},
		qs: []pack[E]{q, v3},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f25[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w[1] = q.a.V
	for i0 := 0; i0 < 2; i0++ {
		e2 = inner(sp[i0])
		w[0] = y.V
		y.V = y.V
	}
	var v2 []cell[E] = []cell[E]{x, x}
	var v3 E = v2[1].V
	v4 := named[E]{V: e1, n: 4}
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v2},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f26(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := px.V
	var v2 [2]rec = q.w
	v3 := w
	sp[0].V = q.a.V
	v4 := twinR{V: x.V, n: 5}
	return outR{
		es: []rec{e1, e2, e3, v1},
		ps: []cellR{x, y},
		ts: []twinR{v4},
		ws: [][2]rec{w, v2, v3},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f27[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := px.V
	var v2 named[E] = named[E]{V: x.V, n: 2}
	for i2 := 0; i2 < 2; i2++ {
		y = cell[E](v2)
	}
	y, q.w = sp[1], q.w
	var v4 = v1
	if c {
		q.a = x
		v2 = v2
		y = cell[E]{V: e2, n: 7}
	} else {
		if !c {
			v2 = v2
			x = y
			v1 = e1
			v5 := v2
			q = pack[E]{a: q.a, w: q.w, s: "b"}
			v2 = v5
		} else {
			sp[0] = cell[E](named[E]{V: q.w[1], n: 7})
			*px = m[1]
			q.a.V = v4
		}
		y = x
	}
	return out[E]{
		es: []E{e1, e2, e3, v1, v4},
		ps: []cell[E]{x, y},
		ns: []named[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f28(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	for _, v1 := range w {
		w = w
		x.V = sp[1].V
		q = q
		e2 = v1
	}
	sp[0] = cellA{V: w[0], n: 1}
	if !c {
		sp[1].V = e2
		for i1 := 0; i1 < 2; i1++ {
			q = q
			changeA(&y, e2)
		}
	}
	if !c {
		for i2 := 0; i2 < 2; i2++ {
			x = y.With(x.V)
		}
	}
	var v4 = q.w[1]
	q.a.V[1] += 17
	v5 := q.a
	var v6 twinA = twinA{V: x.V, n: 8}
	v6 = v6
	return outA{
		es: [][2]int{e1, e2, e3, v4},
		ps: []cellA{x, y, v5},
		ts: []twinA{v6},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f29[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := named[E]{V: e1, n: 4}
	q = q
	if !c {
		q.w = q.w
	} else {
		e3 = q.w[1]
		y = cell[E]{V: px.V, n: 3}
		v1 = named[E]{V: e1, n: 0}
	}
	v2 := []cell[E]{x, q.a}
	var v3 cell[E] = cell[E]{V: v1.V, n: 1}
	v4 := map[int]cell[E]{1: q.a, 2: *px}
	var v5 = sp[0]
	q = q
	var v6 twin[E] = twin[E]{V: x.V, n: 7}
	if !c {
		for i6 := 0; i6 < 2; i6++ {
			q.a.V = sp[1].V
			q = q
			v3.V = px.V
			v8 := v1.V
			y = x
			x.V = v8
		}
		x = cell[E](v6)
		v3, y = y, v3
		v9 := px.V
		v6 = v6
		e1 = v9
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v3, v5},
		ts: []twin[E]{v6},
		ns: []named[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v2},
		ms: []map[int]cell[E]{m, v4},
		ps2: []cell[E]{*px},
	}
}

func f30(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	q = packR{a: cellR(twinR{V: x.V, n: 6}), w: w, s: "a"}
	px.V = w[0]
	var v1 = *px
	q.w = w
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f31[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q.a.V
	for i1 := 0; i1 < 2; i1++ {
		sp[i1].V = e1
		px.V = y.V
		v3 := twin[E]{V: q.w[i1], n: 0}
		q = q
		_ = v3
	}
	w, q.w = q.w, w
	changeK(&x, e1)
	v4 := *px
	q = q
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f32[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := e3
	if c {
		v1, e3 = e3, v1
	} else {
		q.w[0][1] += 70
		x = sp[1]
		for _, v2 := range sp {
			y = cell[E]{V: e1, n: 5}
			y = y
			w[1] = e1
			x = v2
		}
		v3 := named[E](sp[0])
		w, q.w = q.w, w
		_ = v3
	}
	e2 = y.V
	sp[1].V = w[1]
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f33[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := x
	v2 := px.V
	for i2 := 0; i2 < 2; i2++ {
		w[i2], q.w = y.V, w
		w = w
		q.a = cell[E]{V: v2, n: 4}
		v4 := q
		for i4 := 0; i4 < 2; i4++ {
			q.a.V = q.a.V
			q.w = q.w
			v6 := v1
			q.w = w
			y = v6
		}
		q = v4
	}
	if !c {
		if c {
			q = q
			w[0] = q.a.V
			v7 := sp[1].V
			sp[0] = q.a
			q.a.V = v7
		} else {
			q.a = cell[E](twin[E]{V: w[1], n: 2})
			w[1], v1.V = v1.V, w[1]
			v1, *px = *px, v1
			v8 := q
			sp[0] = v1
			q = v8
		}
		if c {
			q = q
		}
		q.a = cell[E]{V: e1, n: 5}
	}
	if c {
		e3 = v1.V
		sp[0] = cell[E]{V: q.a.V, n: 1}
		q.w = w
		v9 := e1
		if c {
			y.V, v2 = v2, y.V
			q = q
			x = *px
		} else {
			y.V = px.V
		}
		e3 = v9
	} else {
		e2 = v1.V
		v1 = *px
		if !c {
			w = q.w
			v1 = y
		}
	}
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f34[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := y
	for _, v2 := range w {
		q.a.V = e3
		*px = cell[E](twin[E]{V: e2, n: 0})
		y = sp[0]
		v3 := named[E]{V: v1.V, n: 2}
		sp[0] = *px
		_ = v3
		e3 = v2
	}
	v4 := w
	if c {
		if !c {
			q.w = w
			*px = cell[E]{V: q.a.V, n: 4}
			q = q
		}
		v1 = q.a
		w = v4
		v5 := e1
		q = q
		e1 = v5
	}
	var v6 cell[E] = x
	v7 := w
	q.a = cell[E](named[E]{V: q.a.V, n: 5})
	y = cell[E]{V: v6.V, n: 0}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1, v6},
		ws: [][2]E{w, v4, v7},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f35(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := *px
	if c {
		*px = q.a
		q = q
	}
	if c {
		if !c {
			func() {
				sp[1] = cellR(namedR{V: w[0], n: 4})
			}()
			x.V = y.V
		} else {
			func() {
				w[1] = e1
				v1.Set(y.V)
			}()
			w = w
			func() {
				func() {
					sp[1] = cellR(twinR{V: e1, n: 8})
					q.a = y.With(e3)
					v2 := cellR(namedR{V: v1.V, n: 0})
					*px = sp[1]
					*px = v2
				}()
				*px = sp[0]
				q.w = w
				v3 := packR{a: x, w: q.w, s: "a"}
				changeR(&q.a, e2)
				q = v3
			}()
		}
		q.w[1] = v1.V
	}
	for _, v4 := range w {
		e1 = q.a.V
		px.V = x.V
		v5 := q
		v1.V = sp[0].V
		q = v5
		w[1] = v4
	}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f36[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	w = q.w
	v1 := named[E]{V: x.V, n: 5}
	for i1 := 0; i1 < 2; i1++ {
		*px = y
		sp[1].V[i1] = 78
		x = x
	}
	q.w = q.w
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f37(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	if !c {
		q = q
		for i0 := 0; i0 < 2; i0++ {
			e2 = e3
		}
	} else {
		y = y
		v2 := cellA{V: px.V, n: 5}
		for _, v3 := range w {
			q.a = x
			x, *px = *px, x
			y = q.a
			e3 = v3
		}
		y = v2
	}
	v4 := w[1]
	q.a = cellA{V: x.V, n: 2}
	v5 := [2][2]int{x.V, q.a.V}
	w[0] = e1
	q = q
	sp[0].V[0] += 75
	y = *px
	v6 := cellA{V: q.a.V, n: 0}
	return outA{
		es: [][2]int{e1, e2, e3, v4},
		ps: []cellA{x, y, v6},
		ws: [][2][2]int{w, v5},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f38[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for _, v1 := range sp {
		for _, v2 := range sp {
			*px = q.a
			v2, q.a = q.a, v2
			x = sp[0]
			y = v2
		}
		v3 := sp[1]
		q = q
		x = v3
		*px = v1
	}
	px.V = e1
	q.a = x
	v4 := sp[1]
	var v5 = w[1]
	for i5 := 0; i5 < 2; i5++ {
		px.V = e3
		if !c {
			sp[0] = m[1]
			v4.V, x = v4.V, m[1]
			v7 := v5
			y = sp[i5]
			x.V = v7
		}
		y = *px
		v8 := named[E]{V: q.w[i5], n: 5}
		x = v4
		_ = v8
	}
	*px = sp[0]
	return out[E]{
		es: []E{e1, e2, e3, v5},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f39[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := *px
	v2 := twin[E]{V: e2, n: 6}
	var v3 = w
	v3 = [2]E{q.w[1], q.w[1]}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ts: []twin[E]{v2},
		ws: [][2]E{w, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f40[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	*px = sp[1]
	y = cell[E]{V: sp[1].V, n: 8}
	x.V, e3 = e3, x.V
	y.V, w[1] = x.V, y.V
	v1 := twin[E]{V: x.V, n: 1}
	var v2 twin[E] = v1
	q = q
	v3 := []cell[E]{cell[E](named[E]{V: y.V, n: 3}), sp[1]}
	w, q = w, q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v1, v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v3},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f41(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	x, *px = *px, x
	e1, px.V = px.V, e1
	v1 := twinR{V: px.V, n: 2}
	y = *px
	v2 := x
	q = packR{a: q.a, w: w, s: "c"}
	v3 := q.a
	e3 = e3
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v2, v3},
		ts: []twinR{v1},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f42(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	if c {
		y = cellA(namedA{V: q.w[1], n: 5})
		q.w[1] = sp[0].V
	}
	v1 := cellA(namedA{V: x.V, n: 1})
	q.a.V[0] = 45
	for i1 := 0; i1 < 2; i1++ {
		w[1][i1] += 40
	}
	y.V = v1.V
	v1 = v1
	q.w = w
	for _, v3 := range w {
		y.V = v1.V
		v3[0] += 32
		v1 = y
		q.w[1] = v3
	}
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v1},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f43[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = cell[E](twin[E]{V: x.V, n: 4})
	sp[1].V, px.V = px.V, sp[1].V
	v1 := *px
	q, y = q, *px
	if c {
		y = q.a
		v2 := w
		if c {
			x = cell[E]{V: v1.V, n: 6}
			q = pack[E]{a: cell[E](named[E]{V: v1.V, n: 5}), w: [2]E{x.V, e2}, s: "c"}
			x = cell[E]{V: e1, n: 5}
			v3 := twin[E]{V: sp[0].V, n: 8}
			sp[0] = m[2]
			_ = v3
		} else {
			y = *px
			v1 = q.a
			*px = m[2]
			v4 := q
			e2 = q.a.V
			q = v4
		}
		q.w = v2
	} else {
		if c {
			x, v1 = cell[E](twin[E]{V: y.V, n: 6}), x
		} else {
			e2 = v1.V
			q = q
			x.V = e2
		}
		y.V, q.a.V = px.V, sp[1].V
	}
	q = q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f44[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		e1 = sp[1].V
		q.w = w
		sp[1] = *px
		v1 := *px
		q = q
		x = v1
	}
	v2 := named[E]{V: q.a.V, n: 4}
	y = sp[1]
	q = q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f45[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		for i1 := 0; i1 < 2; i1++ {
			q.a.Set(px.V)
			func() {
				q.w[1] = sp[i0].V
			}()
		}
		if !c {
			y.V, e2 = e2, y.V
			q.a = sp[i0]
			v3 := w
			q.a.V[0] += 57
			q.w = v3
		}
		q = q
	}
	e2 = w[0]
	v4 := named[E]{V: e3, n: 6}
	q = q
	if c {
		px.V = sp[0].V
		v5 := twin[E]{V: q.w[1], n: 2}
		for i5 := 0; i5 < 2; i5++ {
			w = q.w
			v4 = v4
			changeK(&q.a, y.V)
			v7 := w[i5]
			px.V = e3
			w[i5] = v7
		}
		_ = v5
	}
	for i7 := 0; i7 < 2; i7++ {
		for i8 := 0; i8 < 2; i8++ {
			q.a.Set(v4.V)
			v10 := twin[E]{V: w[i8], n: 7}
			sp[0] = cell[E]{V: sp[i8].V, n: 8}
			_ = v10
		}
		q.w[i7] = sp[i7].V
		sp[0] = q.a
	}
	for i10 := 0; i10 < 2; i10++ {
		v4 = v4
		y = otherK(q.a, y)
		sp[0] = cell[E]{V: px.V, n: 6}
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f46(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := q.w[1]
	v2 := namedR{V: q.w[0], n: 4}
	w[1] = e3
	var v3 = w
	v4 := x
	v5 := v2
	v6 := *px
	v7 := v4
	return outR{
		es: []rec{e1, e2, e3, v1},
		ps: []cellR{x, y, v4, v6, v7},
		ns: []namedR{v2, v5},
		ws: [][2]rec{w, v3},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f47[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := *px
	var v2 twin[E] = twin[E]{V: q.w[0], n: 2}
	v3 := v2
	v4 := []E{y.V, e3}
	if c {
		for i4 := 0; i4 < 2; i4++ {
			v1 = y
		}
		q.a = y
		if c {
			q = q
			q = q
			q.a = cell[E]{V: w[1], n: 6}
		}
	} else {
		q.w = w
		sp[0] = x
		for i5 := 0; i5 < 2; i5++ {
			v2.V = v3.V
			q.a.V = e2
			y = sp[i5]
		}
		v7 := named[E]{V: v2.V, n: 2}
		for _, v8 := range sp {
			sp[1].V = q.w[1]
			w[0] = q.a.V
			*px = v8
		}
		_ = v7
	}
	v9 := named[E]{V: e3, n: 3}
	v1.V = e1
	q.w = q.w
	for _, v10 := range v4 {
		e2 = v10
		if c {
			v2.V, q.w[1] = v3.V, x.V
			v1 = sp[0]
		}
		v11 := named[E](v3)
		for i11 := 0; i11 < 2; i11++ {
			sp[i11], v1 = v1, sp[i11]
			v1, x = x, cell[E](twin[E]{V: v2.V, n: 3})
		}
		v9 = v11
		px.V = v10
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ts: []twin[E]{v2, v3},
		ns: []named[E]{v9},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v4},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f48[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		q.w = q.w
		if !c {
			y.V = w[1]
			q.a.Set(q.a.V)
			v2 := q
			sp[0] = cell[E]{V: x.V, n: 3}
			q = v2
		}
	}
	q = q
	x, q.w = sp[1], w
	v3 := cell[E](named[E]{V: px.V, n: 8})
	w, x = q.w, *px
	if !c {
		if !c {
			func() {
				func() {
					sp[1].V = x.V
					v3 = cell[E](named[E](twin[E]{V: e3, n: 5}))
					q.w[1] = (*px).V
					v4 := q.a
					y.V = (*px).V
					q.a = v4
				}()
				v5 := named[E]{V: e1, n: 1}
				sp[1] = x
				_ = v5
			}()
		}
		q = q
		w = q.w
	}
	q = q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f49(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	q = q
	v1 := w
	for _, v2 := range sp {
		if !c {
			*px = cellA{V: e1, n: 4}
			e1 = sp[1].V
		}
		e2 = e1
		x = v2
	}
	sp[0].V = q.a.V
	v1 = q.w
	sp[1].V = px.V
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y},
		ws: [][2][2]int{w, v1},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f50[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q.a
	var v2 E = e3
	q.w = q.w
	v3 := w
	v4 := q.a
	v5 := named[E]{V: y.V, n: 7}
	v6 := px.V
	sp[0] = cell[E](twin[E]{V: v4.V, n: 2})
	return out[E]{
		es: []E{e1, e2, e3, v2, v6},
		ps: []cell[E]{x, y, v1, v4},
		ns: []named[E]{v5},
		ws: [][2]E{w, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f51[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	sp[1] = x
	x = x
	q.w = w
	v1 := sp[0]
	v2 := q.w
	var v3 map[int]cell[E] = map[int]cell[E]{1: v1, 2: sp[1]}
	x = cell[E](twin[E](*px))
	for _, v4 := range w {
		y = cell[E]{V: v1.V, n: 0}
		e1 = x.V
		sp[1].V = v4
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v3},
		ps2: []cell[E]{*px},
	}
}

func f52[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := e2
	q = q
	e3[0] = 46
	v2 := [2]E{e2, e2}
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f53[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := y
	q = q
	v2 := y
	q.w, w = w, q.w
	if !c {
		e2, q.w[0] = v2.V, v1.V
		x = *px
		if !c {
			q = q
			v3 := named[E]{V: e2, n: 1}
			w[0] = q.a.V
			_ = v3
		} else {
			v2 = cell[E](named[E]{V: e1, n: 4})
			sp[1] = sp[0]
			w[1] = e1
		}
		v4 := px.V
		if !c {
			q.a = y
			y = y
		}
		q.w[1] = v4
	} else {
		q.a.V = y.V
		w[0], q.w[1] = q.w[1], w[0]
		x.V = e1
		v5 := named[E]{V: q.w[1], n: 0}
		v1 = cell[E](twin[E]{V: e3, n: 8})
		_ = v5
	}
	e1, q.w = q.a.V, w
	if c {
		px.V = v2.V
		q = q
		v6 := q
		for i6 := 0; i6 < 2; i6++ {
			y = cell[E]{V: v2.V, n: 8}
			w[i6] = x.V
			x = v1
			v8 := named[E]{V: v1.V, n: 6}
			v2 = sp[0]
			_ = v8
		}
		q = v6
	} else {
		for _, v9 := range sp {
			w = q.w
			y.V = sp[1].V
			q = q
			v10 := x.V
			q.w = q.w
			sp[1].V = v10
			y = v9
		}
	}
	var v11 twin[E] = twin[E]{V: e3, n: 3}
	var v12 twin[E] = v11
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1, v2},
		ts: []twin[E]{v11, v12},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f54[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e1 = e2
	v1 := sp[0]
	q.w[1] = innerK(sp[1])
	v1 = x
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f55[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = twin[E]{V: q.a.V, n: 7}
	w[0][0] = 59
	v2 := *px
	v3 := named[E]{V: e2, n: 1}
	v4 := v1
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2},
		ts: []twin[E]{v1, v4},
		ns: []named[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f56(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	q = packR{a: cellR(namedR{V: q.w[1], n: 4}), w: w, s: "a"}
	for _, v1 := range w {
		q.w = w
		*px = m[1]
		v2 := q.w
		*px = sp[1]
		q.w = v2
		w[1] = v1
	}
	v3 := q.a
	q.a = *px
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v3},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f57[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for _, v1 := range w {
		q.a, *px = *px, q.a
		w[1] = w[0]
		if c {
			q.w[0] = e2
		}
		v2 := q
		e2 = px.V
		q = v2
		q.a.V = v1
	}
	for i2 := 0; i2 < 2; i2++ {
		y = cell[E]{V: e1, n: 7}
		e2 = e2
		v4 := w
		y = cell[E](named[E]{V: q.a.V, n: 2})
		q.w = v4
	}
	var v5 cell[E] = m[1]
	y, x = x, y
	v5, x = *px, cell[E]{V: y.V, n: 2}
	var v6 = twin[E]{V: px.V, n: 6}
	v7 := q.w
	if !c {
		q = q
		v8 := cell[E](named[E]{V: e2, n: 1})
		y.V = sp[0].V
		v5 = v8
	} else {
		if c {
			q.w = w
			v9 := named[E]{V: v6.V, n: 1}
			w[0] = sp[1].V
			_ = v9
		}
		sp[0] = *px
		*px, x = x, *px
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v5},
		ts: []twin[E]{v6},
		ws: [][2]E{w, v7},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f58(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := &q.a.V
	y.V = innerR(*px)
	for _, v2 := range sp {
		y = v2
		func() {
			q.a = *px
			*v1 = e2
			x = y
			v3 := twinR{V: sp[1].V, n: 4}
			q.a = x
			_ = v3
		}()
		sp[1] = v2
	}
	v4 := []cellR{sp[1], sp[1]}
	*px = x
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp, v4},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
		es2: []rec{*v1},
	}
}

func f59[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 map[int]cell[E] = map[int]cell[E]{1: x, 2: cell[E]{V: q.a.V, n: 8}}
	sp[0].V = w[0]
	for i1 := 0; i1 < 2; i1++ {
		sp[1] = sp[i1]
		q.a.V, y.V = y.V, q.a.V
		sp[i1].V[i1] += 54
	}
	v3 := q.a.V
	v4 := cell[E]{V: sp[1].V, n: 3}
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v1},
		ps2: []cell[E]{*px},
	}
}

func vA(k int) [2]int     { return [2]int{k, k + 50} }
func vR(k int) rec        { return rec{[2]int{k, k + 50}, fmt.Sprint("r", k)} }
func vAA(k int) [2][2]int { return [2][2]int{{k, k + 50}, {k + 100, k + 150}} }
func vI(k int) int        { return k }
func vS(k int) string     { return fmt.Sprint("s", k) }
func vD(k int) duo        { return duo{k, k + 50} }
func vB(k int) box        { return box{vR(k)} }

func part0() {
	runR("f0", vR, f0)
	runR("f1", vR, f1)
	runK("f2 [2]int", vA, f2[[2]int])
	runK("f2 duo", vD, f2[duo])
	runR("f3", vR, f3)
	run("f4 box", vB, f4[box])
	run("f4 [2][2]int", vAA, f4[[2][2]int])
	run("f4 [2]int", vA, f4[[2]int])
	run("f4 [2]int", vA, f4[[2]int])
	runK("f5 [2]int", vA, f5[[2]int])
	runK("f5 duo", vD, f5[duo])
	run("f6 box", vB, f6[box])
	run("f6 int", vI, f6[int])
	run("f6 [2][2]int", vAA, f6[[2][2]int])
	run("f6 [2]int", vA, f6[[2]int])
	runR("f7", vR, f7)
	runA("f8", vA, f8)
	run("f9 [2][2]int", vAA, f9[[2][2]int])
	run("f9 int", vI, f9[int])
	run("f9 [2]int", vA, f9[[2]int])
	run("f9 [2]int", vA, f9[[2]int])
	runA("f10", vA, f10)
	run("f11 rec", vR, f11[rec])
	run("f11 duo", vD, f11[duo])
	run("f11 [2]int", vA, f11[[2]int])
	run("f11 [2]int", vA, f11[[2]int])
	runR("f12", vR, f12)
	runK("f13 [2]int", vA, f13[[2]int])
	runK("f13 duo", vD, f13[duo])
	runK("f14 [2]int", vA, f14[[2]int])
	runK("f14 duo", vD, f14[duo])
	run("f15 [2]int", vA, f15[[2]int])
	run("f15 rec", vR, f15[rec])
	run("f15 [2][2]int", vAA, f15[[2][2]int])
	run("f15 [2]int", vA, f15[[2]int])
	runK("f16 [2]int", vA, f16[[2]int])
	runK("f16 duo", vD, f16[duo])
	runA("f17", vA, f17)
	run("f18 [2]int", vA, f18[[2]int])
	run("f18 string", vS, f18[string])
}

func part1() {
	run("f18 rec", vR, f18[rec])
	run("f18 [2]int", vA, f18[[2]int])
	runA("f19", vA, f19)
	runR("f20", vR, f20)
	run("f21 [2]int", vA, f21[[2]int])
	run("f21 [2][2]int", vAA, f21[[2][2]int])
	run("f21 box", vB, f21[box])
	run("f21 [2]int", vA, f21[[2]int])
	run("f22 string", vS, f22[string])
	run("f22 [2][2]int", vAA, f22[[2][2]int])
	run("f22 duo", vD, f22[duo])
	run("f22 [2]int", vA, f22[[2]int])
	run("f23 int", vI, f23[int])
	run("f23 string", vS, f23[string])
	run("f23 rec", vR, f23[rec])
	run("f23 [2]int", vA, f23[[2]int])
	run("f24 [2]int", vA, f24[[2]int])
	run("f24 string", vS, f24[string])
	run("f24 rec", vR, f24[rec])
	run("f24 [2]int", vA, f24[[2]int])
	run("f25 [2][2]int", vAA, f25[[2][2]int])
	run("f25 int", vI, f25[int])
	run("f25 duo", vD, f25[duo])
	run("f25 [2]int", vA, f25[[2]int])
	runR("f26", vR, f26)
	run("f27 string", vS, f27[string])
	run("f27 rec", vR, f27[rec])
	run("f27 [2]int", vA, f27[[2]int])
	run("f27 [2]int", vA, f27[[2]int])
	runA("f28", vA, f28)
	run("f29 duo", vD, f29[duo])
	run("f29 [2]int", vA, f29[[2]int])
	run("f29 box", vB, f29[box])
	run("f29 [2]int", vA, f29[[2]int])
	runR("f30", vR, f30)
	runK("f31 [2]int", vA, f31[[2]int])
	runK("f31 duo", vD, f31[duo])
	runK("f32 [2]int", vA, f32[[2]int])
	runK("f32 duo", vD, f32[duo])
	run("f33 int", vI, f33[int])
}

func part2() {
	run("f33 duo", vD, f33[duo])
	run("f33 [2]int", vA, f33[[2]int])
	run("f33 [2]int", vA, f33[[2]int])
	run("f34 duo", vD, f34[duo])
	run("f34 string", vS, f34[string])
	run("f34 [2]int", vA, f34[[2]int])
	run("f34 [2]int", vA, f34[[2]int])
	runR("f35", vR, f35)
	runK("f36 [2]int", vA, f36[[2]int])
	runK("f36 duo", vD, f36[duo])
	runA("f37", vA, f37)
	run("f38 [2]int", vA, f38[[2]int])
	run("f38 box", vB, f38[box])
	run("f38 int", vI, f38[int])
	run("f38 [2]int", vA, f38[[2]int])
	runK("f39 [2]int", vA, f39[[2]int])
	runK("f39 duo", vD, f39[duo])
	run("f40 duo", vD, f40[duo])
	run("f40 int", vI, f40[int])
	run("f40 string", vS, f40[string])
	run("f40 [2]int", vA, f40[[2]int])
	runR("f41", vR, f41)
	runA("f42", vA, f42)
	run("f43 [2][2]int", vAA, f43[[2][2]int])
	run("f43 string", vS, f43[string])
	run("f43 int", vI, f43[int])
	run("f43 [2]int", vA, f43[[2]int])
	run("f44 [2]int", vA, f44[[2]int])
	run("f44 box", vB, f44[box])
	run("f44 int", vI, f44[int])
	run("f44 [2]int", vA, f44[[2]int])
	runK("f45 [2]int", vA, f45[[2]int])
	runK("f45 duo", vD, f45[duo])
	runR("f46", vR, f46)
	run("f47 rec", vR, f47[rec])
	run("f47 box", vB, f47[box])
	run("f47 [2]int", vA, f47[[2]int])
	run("f47 [2]int", vA, f47[[2]int])
	run("f48 [2]int", vA, f48[[2]int])
	run("f48 int", vI, f48[int])
}

func part3() {
	run("f48 string", vS, f48[string])
	run("f48 [2]int", vA, f48[[2]int])
	runA("f49", vA, f49)
	run("f50 string", vS, f50[string])
	run("f50 rec", vR, f50[rec])
	run("f50 duo", vD, f50[duo])
	run("f50 [2]int", vA, f50[[2]int])
	run("f51 duo", vD, f51[duo])
	run("f51 rec", vR, f51[rec])
	run("f51 int", vI, f51[int])
	run("f51 [2]int", vA, f51[[2]int])
	runK("f52 [2]int", vA, f52[[2]int])
	runK("f52 duo", vD, f52[duo])
	run("f53 [2][2]int", vAA, f53[[2][2]int])
	run("f53 box", vB, f53[box])
	run("f53 rec", vR, f53[rec])
	run("f53 [2]int", vA, f53[[2]int])
	runK("f54 [2]int", vA, f54[[2]int])
	runK("f54 duo", vD, f54[duo])
	runK("f55 [2]int", vA, f55[[2]int])
	runK("f55 duo", vD, f55[duo])
	runR("f56", vR, f56)
	run("f57 string", vS, f57[string])
	run("f57 box", vB, f57[box])
	run("f57 [2][2]int", vAA, f57[[2][2]int])
	run("f57 [2]int", vA, f57[[2]int])
	runR("f58", vR, f58)
	runK("f59 [2]int", vA, f59[[2]int])
	runK("f59 duo", vD, f59[duo])
}

func main() {
	part0()
	part1()
	part2()
	part3()
}
