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

func f0[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := y
	for i1 := 0; i1 < 2; i1++ {
		x.V = e1
		w[0], q.a.V = q.a.V, w[0]
	}
	var v3 = pass(y, x)
	for _, v4 := range sp {
		q.w = q.w
		v1.V = q.w[0]
		sp[0] = v4
	}
	q = q
	x.V, q.w[1] = q.w[1], x.V
	q = q
	if c {
		v3 = cell[E]{V: e1, n: 8}
		v3, *px = *px, v3
		*px = x
	}
	for i4 := 0; i4 < 2; i4++ {
		if !c {
			w = w
			v6 := twin[E]{V: px.V, n: 5}
			v1 = *px
			_ = v6
		} else {
			q.a.Set(v3.V)
			v7 := pack[E]{a: q.a, w: q.w, s: "a"}
			e1 = px.V
			q = v7
		}
		q.w[0] = v3.V
		v8 := e2
		q.w[0] = x.V
		v3.V = v8
	}
	var v9 = other(*px, x)
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1, v3, v9},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f1[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		q = q
		x = y
		v1 := q.w
		*px = cell[E](named[E]{V: e2, n: 0})
		q.w = v1
	} else {
		x.V = q.w[0]
		q.a = m[2]
		q = q
	}
	v2 := []cell[E]{cell[E]{V: x.V, n: 5}, cell[E](named[E]{V: q.a.V, n: 4})}
	v3 := []cell[E]{x, q.a}
	y, e3 = cell[E](twin[E]{V: x.V, n: 2}), q.a.V
	var v4 = named[E]{V: e1, n: 6}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v2, v3},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f2[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := twin[E]{V: e3, n: 1}
	v2 := []E{q.a.V, q.w[1]}
	v3 := &x
	if c {
		q.w, w = w, q.w
		*px = other(sp[1], sp[0])
	}
	q = q
	change(&y, q.a.V)
	func() {
		sp[0].V = sp[1].V
		*v3 = sp[0]
	}()
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v2},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px, *v3},
	}
}

func f3[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if c {
		w = q.w
	}
	y = y
	if c {
		px.V = e1
		v1 := q
		x = sp[1]
		q = v1
	}
	w, q.w = q.w, w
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

func f4[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	for i0 := 0; i0 < 2; i0++ {
		q.a = y
		w[1][i0] += 97
		q.a = *px
		v2 := q.w
		x = cell[E](twin[E]{V: sp[1].V, n: 3})
		w = v2
	}
	v3 := y.V
	var v4 named[E] = named[E]{V: v3, n: 4}
	if c {
		v3 = q.w[1]
		w = w
		y = cell[E](twin[E]{V: y.V, n: 7})
	}
	var v5 = v4
	x = x
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v4, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f5[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y = sp[1]
	sp[0] = sp[1]
	for i0 := 0; i0 < 2; i0++ {
		q.a.V = e3
	}
	if c {
		e3 = sp[0].V
		v2 := m[1]
		y.V = w[0]
		q.a = v2
	}
	var v3 = twin[E]{V: sp[1].V, n: 3}
	q.a = q.a
	v4 := cell[E]{V: v3.V, n: 0}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4},
		ts: []twin[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f6[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := map[int]cell[E]{1: sp[1], 2: x}
	q = pack[E]{a: cell[E](named[E]{V: x.V, n: 5}), w: q.w, s: "a"}
	sp[1].V = y.V
	q, w = q, w
	q.a.Set(e1)
	y = q.a
	q = q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v1},
		ps2: []cell[E]{*px},
	}
}

func f7[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = twin[E]{V: sp[0].V, n: 4}
	var v2 E = q.w[0]
	v2 = sp[1].V
	q = q
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f8(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := x
	if !c {
		if !c {
			x = v1.With(sp[1].V)
		} else {
			v1 = q.a.With(e1)
			v1.V = e3
		}
		v2 := y
		for _, v3 := range sp {
			v3.Set(x.V)
			v3.V = v3.V
			sp[0].V = innerR(*px)
			v1 = v3
		}
		y = v2
	}
	if c {
		*px, q.a = q.a, *px
		x = cellR(twinR(namedR{V: sp[0].V, n: 5}))
	} else {
		q.w = w
		y.V = x.V
		y = *px
	}
	sp[0] = *px
	y = cellR{V: x.V, n: 3}
	q.a = v1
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

func f9(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := q
	q = q
	x.V = e3
	e1 = v1.w[1]
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q, v1},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f10(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	*px = cellR{V: e3, n: 3}
	for i0 := 0; i0 < 2; i0++ {
		*px = sp[1]
		q.a, e3 = cellR(twinR{V: y.V, n: 2}), e2
	}
	var v2 rec = sp[1].V
	*px = q.a
	return outR{
		es: []rec{e1, e2, e3, v2},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f11[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := sp[1].V
	if c {
		for i1 := 0; i1 < 2; i1++ {
			q = q
		}
		v1 = px.V
		for i2 := 0; i2 < 2; i2++ {
			q.a, *px = *px, q.a
			v4 := sp[1]
			q = q
			*px = v4
		}
	} else {
		q.a.V = q.w[0]
	}
	v5 := []E{q.w[1], y.V}
	sp[1].V[0] = 64
	w[0][0] += 82
	q.w[1] = q.a.V
	w, q.a = q.w, sp[1]
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v5},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f12(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	w = q.w
	if c {
		q = q
		q = q
		w = w
	}
	x = y
	v1 := *px
	if c {
		e3 = x.V
		sp[0] = v1
	} else {
		if c {
			e2, sp[0].V = sp[0].V, e2
			v2 := q.w[1]
			v1 = q.a
			px.V = v2
		}
		w[0] = e2
	}
	if !c {
		if !c {
			q = q
			y = cellR{V: w[0], n: 8}
			q.w = w
		}
	}
	if !c {
		q = q
		v3 := q.w
		q.w[1], e3 = e3, q.w[1]
		q.w = v3
	} else {
		y.V = y.V
	}
	y.V = x.V
	v4 := q.w[0]
	if c {
		if c {
			q = packR{a: y, w: [2]rec{w[0], y.V}, s: "c"}
		} else {
			x.V = e2
			q.w = w
			e1 = e2
		}
		v5 := q.w
		v1 = sp[1]
		q.w = v5
	}
	return outR{
		es: []rec{e1, e2, e3, v4},
		ps: []cellR{x, y, v1},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f13[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		y.V = e1
		q = q
		v1 := pack[E]{a: cell[E](named[E]{V: sp[0].V, n: 5}), w: q.w, s: "b"}
		for _, v2 := range sp {
			w[0] = e1
			w = w
			q = pack[E]{a: sp[0], w: q.w, s: "b"}
			v3 := twin[E]{V: w[0], n: 5}
			y = x
			_ = v3
			x = v2
		}
		q = v1
	}
	v4 := q.w[0]
	q.w = [2]E{e1, sp[0].V}
	if c {
		y = m[1]
		v5 := q
		px.V = e2
		q = v5
	}
	return out[E]{
		es: []E{e1, e2, e3, v4},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f14[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		e3 = q.a.V
		q.w = q.w
		q.w[i0] = e3
		v2 := cell[E]{V: e2, n: 4}
		q = q
		*px = v2
	}
	for i2 := 0; i2 < 2; i2++ {
		*px, x = x, *px
	}
	q = pack[E]{a: y, w: [2]E{y.V, e1}, s: "a"}
	v4 := &q
	v5 := []cell[E]{cell[E]{V: x.V, n: 6}, y}
	v6 := twin[E]{V: e2, n: 7}
	v6 = twin[E](named[E]{V: q.a.V, n: 1})
	v4.a = sp[1]
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v6},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v5},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
		qs2: []pack[E]{*v4},
	}
}

func f15[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = q
	for i1 := 0; i1 < 2; i1++ {
		func() {
			q.w = v1.w
			*px = cell[E](twin[E]{V: q.w[i1], n: 3})
			v1.w[0], q.a = q.a.V, y
		}()
		v1 = v1
		v3 := v1
		y = cell[E](named[E]{V: q.w[i1], n: 0})
		q = v3
	}
	e2 = e3
	v1.a = y
	sp[1] = q.a
	v4 := []E{x.V, q.w[0]}
	sp[0] = cell[E](named[E]{V: e1, n: 8})
	if c {
		q = v1
		for _, v5 := range sp {
			v1.a = v1.a
			y = y.With(e3)
			v1 = v1
			x = v5
		}
		q.w = w
	}
	*px = *px
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q, v1},
		ses: [][]E{v4},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f16[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y, *px = *px, y
	if c {
		for i0 := 0; i0 < 2; i0++ {
			q = q
		}
	}
	q.a.V[0] += 11
	e2, y.V = y.V, e2
	x = x
	q.a.V[1] += 79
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

func f17(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	e3 = (*px).V
	sp[0] = cellR(namedR{V: w[1], n: 2})
	v1 := m[1]
	var v2 = [2]rec{q.w[1], e1}
	var v3 = namedR{V: v2[1], n: 8}
	q.a, *px = *px, q.a
	for _, v4 := range sp {
		x.V = (*px).V
		if !c {
			x = v4
			v4 = q.a.With(v1.V)
			func() {
				*px = m[1]
				q.w = w
				x.V = e2
				v5 := q.w
				q = q
				w = v5
			}()
		}
		v6 := namedR{V: v4.V, n: 0}
		px.V = w[1]
		v3 = v6
		x = v4
	}
	w = q.w
	if !c {
		*px = x
		if !c {
			func() {
				changeR(&q.a, v2[1])
				q.a = x.With(q.w[0])
				q = q
			}()
			v2[0] = x.V
			v7 := twinR{V: q.a.V, n: 3}
			func() {
				px.V = v1.V
			}()
			_ = v7
		}
		changeR(&x, y.V)
		v8 := q
		q.a, v1 = v1, q.a
		q = v8
	}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ns: []namedR{v3},
		ws: [][2]rec{w, v2},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f18[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e3, y.V = y.V, e3
	v1 := named[E]{V: px.V, n: 6}
	if c {
		for _, v2 := range w {
			q.w[0] = y.V
			q.a.V = v2
		}
		if !c {
			sp[0] = x
			*px = other(*px, m[2])
		} else {
			q.a = x
		}
		w = q.w
	}
	for i2 := 0; i2 < 2; i2++ {
		y = q.a
		if !c {
			q.w = w
			change(&y, v1.V)
			func() {
				q.a = *px
			}()
		} else {
			func() {
				sp[1] = y
				y.V = e1
			}()
		}
	}
	v4 := y
	var v5 = twin[E]{V: q.a.V, n: 3}
	if c {
		v5 = v5
	} else {
		v5.V = e3
		sp[0] = cell[E](v5)
		v6 := v5
		if c {
			q.a.V = y.V
			y = y
			x = v4
			v7 := e3
			v1 = named[E]{V: w[0], n: 7}
			q.a.V = v7
		} else {
			func() {
				v1 = named[E](v5)
				x = q.a
				q = q
			}()
			change(&y, v1.V)
		}
		v5 = v6
	}
	var v8 = y.V
	v5 = v5
	return out[E]{
		es: []E{e1, e2, e3, v8},
		ps: []cell[E]{x, y, v4},
		ts: []twin[E]{v5},
		ns: []named[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f19(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	x = m[1]
	q.w = q.w
	w[1] = sp[1].V
	v1 := twinA{V: x.V, n: 4}
	v2 := map[int]cellA{1: q.a, 2: x}
	v3 := q.a.V
	for _, v4 := range sp {
		e1 = e3
		changeA(&q.a, e3)
		x = cellA(namedA{V: y.V, n: 7})
		v5 := twinA{V: v4.V, n: 6}
		y.V = innerA(*px)
		v1 = v5
		y = v4
	}
	y = y
	v6 := x
	v1.V = v1.V
	return outA{
		es: [][2]int{e1, e2, e3, v3},
		ps: []cellA{x, y, v6},
		ts: []twinA{v1},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m, v2},
		ps2: []cellA{*px},
	}
}

func f20[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		y = sp[1]
	}
	w = q.w
	v1 := twin[E]{V: w[1], n: 0}
	*px = x
	if c {
		v1.V, w = q.w[0], q.w
		if !c {
			q.w = w
			e3 = y.V
			px.V = y.V
		}
	}
	sp[0] = x
	v2 := x
	if c {
		for i2 := 0; i2 < 2; i2++ {
			v1 = twin[E]{V: e2, n: 0}
		}
		v4 := v1
		v2 = sp[0]
		v1 = v4
	} else {
		*px = cell[E](v1)
		for _, v5 := range w {
			v2.V = x.V
			v5 = x.V
			x = x
			v6 := named[E]{V: v5, n: 4}
			q = q
			_ = v6
			v1.V = v5
		}
		y = *px
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f21(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := sp[1]
	sp[0].V[1] += 46
	v2 := w[0]
	v3 := []cellA{cellA{V: sp[0].V, n: 4}, cellA{V: w[0], n: 2}}
	v1 = v1
	v4 := packA{a: v3[1], w: q.w, s: "a"}
	func() {
		w = [2][2]int{q.a.V, v4.a.V}
		v3[0] = x
		v4.a = sp[0]
	}()
	v3[1] = cellA{V: x.V, n: 0}
	e2[0] += 71
	if c {
		e2, sp[0].V = sp[0].V, e2
	}
	return outA{
		es: [][2]int{e1, e2, e3, v2},
		ps: []cellA{x, y, v1},
		ws: [][2][2]int{w},
		qs: []packA{q, v4},
		sps: [][]cellA{sp, v3},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f22[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q.a.V
	v2 := q.a
	if c {
		w = q.w
		q = q
		v1 = x.V
		v3 := q
		for i3 := 0; i3 < 2; i3++ {
			q = q
			w = q.w
			y = x
			v5 := v2.V
			e2[1] = 53
			e2 = v5
		}
		q = v3
	} else {
		if !c {
			q = q
			q.a.V, e2 = e2, q.a.V
			v6 := q.w
			v2, w = m[1], w
			q.w = v6
		}
		q.a = *px
		q = q
	}
	v7 := []cell[E]{cell[E]{V: e1, n: 0}, cell[E]{V: e3, n: 7}}
	sp[0] = v7[0]
	if c {
		w = w
		w, q.w = q.w, w
		y = cell[E]{V: v1, n: 8}
	}
	v8 := twin[E]{V: q.a.V, n: 6}
	v9 := x
	v10 := []E{e2, sp[1].V}
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v2, v9},
		ts: []twin[E]{v8},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v10},
		sps: [][]cell[E]{sp, v7},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f23[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	w[0], q.w = e2, [2]E{e1, y.V}
	v1 := [2]E{w[0], e2}
	if c {
		e3 = e3
		sp[0].V = y.V
		q = q
		v2 := named[E]{V: v1[1], n: 5}
		y = cell[E]{V: e2, n: 7}
		_ = v2
	} else {
		if !c {
			w = v1
		} else {
			sp[0] = y
			sp[0] = sp[1]
			v1 = v1
		}
		q.a = q.a
		y = cell[E]{V: px.V, n: 1}
		v3 := w
		sp[0] = sp[0]
		v1 = v3
	}
	v4 := *px
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w, v1},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f24(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	y = cellA(namedA{V: x.V, n: 0})
	sp[0].V, w[1] = w[1], sp[0].V
	v1 := *px
	v2 := [2][2]int{px.V, e2}
	v3 := namedA{V: px.V, n: 8}
	var v4 = v1
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v1, v4},
		ns: []namedA{v3},
		ws: [][2][2]int{w, v2},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f25[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		q.w[0] = w[1]
	}
	v1 := named[E]{V: w[0], n: 8}
	for i1 := 0; i1 < 2; i1++ {
		q.a.V[0] = 67
		q = pack[E]{a: cell[E](v1), w: q.w, s: "b"}
		for i2 := 0; i2 < 2; i2++ {
			w = q.w
			v4 := sp[1]
			e2, sp[i2].V = sp[i2].V, e2
			sp[i2] = v4
		}
	}
	var v5 = y.V
	for i5 := 0; i5 < 2; i5++ {
		x = cell[E]{V: y.V, n: 4}
	}
	v7 := twin[E]{V: e3, n: 2}
	if !c {
		q.w = w
	}
	if !c {
		for i7 := 0; i7 < 2; i7++ {
			y.V[i7] = 70
			y = sp[i7]
			*px = x
		}
	}
	if c {
		x = cell[E]{V: v5, n: 4}
	}
	return out[E]{
		es: []E{e1, e2, e3, v5},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v7},
		ns: []named[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f26[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	*px = y
	v1 := []E{e3, px.V}
	q.w[1] = y.V
	for i1 := 0; i1 < 2; i1++ {
		px.V = px.V
		e1, y.V = y.V, e1
	}
	var v3 twin[E] = twin[E]{V: sp[1].V, n: 1}
	v4 := named[E](q.a)
	w, q.w = q.w, w
	v5 := e2
	y = y
	e2[0] = 82
	return out[E]{
		es: []E{e1, e2, e3, v5},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v3},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f27[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if c {
		q.w = w
		w = w
		v1 := named[E]{V: w[1], n: 2}
		if c {
			sp[0], q.a = q.a, sp[0]
			x = pass(sp[0], sp[1])
			change(&y, q.a.V)
		} else {
			e1 = e3
		}
		_ = v1
	}
	q.w[1] = e1
	var v2 = twin[E]{V: sp[0].V, n: 7}
	v3 := pack[E]{a: cell[E]{V: y.V, n: 0}, w: q.w, s: "c"}
	if c {
		y = sp[0]
		v4 := named[E]{V: sp[0].V, n: 4}
		v2 = v2
		_ = v4
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q, v3},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f28[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if c {
		sp[1], x = x, sp[1]
		x = cell[E]{V: x.V, n: 5}
	} else {
		sp[1].V = q.a.V
		y = sp[1]
		y = x
	}
	q.w = q.w
	var v1 cell[E] = sp[1]
	sp[1] = q.a
	for i1 := 0; i1 < 2; i1++ {
		px.V[i1] += 44
		v3 := y.V
		w = w
		v1.V = v3
	}
	e1[1] = 52
	w = w
	for _, v4 := range sp {
		e2 = px.V
		x = x
		v1 = v4
	}
	v5 := q.a.V
	return out[E]{
		es: []E{e1, e2, e3, v5},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f29[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		q = q
		if !c {
			x = cell[E]{V: sp[i0].V, n: 7}
			q = q
		}
		v2 := q.w
		if c {
			x = x
			*px, sp[i0] = sp[i0], *px
			q.w[i0] = q.a.V
		} else {
			w[1] = px.V
			e1 = w[1]
			w = q.w
			v3 := [2]E{y.V, q.w[i0]}
			q = q
			w = v3
		}
		q.w = v2
	}
	if c {
		q = q
		v4 := named[E]{V: w[0], n: 2}
		*px = x
		_ = v4
	} else {
		w = q.w
	}
	e1, y.V = y.V, e1
	q = pack[E]{a: x, w: [2]E{e2, q.a.V}, s: "a"}
	var v5 pack[E] = q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q, v5},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f30[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q
	v2 := x.V
	if c {
		for _, v3 := range sp {
			y = cell[E](named[E]{V: sp[1].V, n: 1})
			q.w[0] = v1.a.V
			sp[1] = v3
		}
		for i3 := 0; i3 < 2; i3++ {
			v1.w = v1.w
			q.a.V = q.a.V
			q.a = q.a
			v5 := twin[E]{V: px.V, n: 2}
			sp[1].V = w[1]
			_ = v5
		}
	} else {
		e3 = sp[0].V
		v1.a = cell[E](twin[E]{V: v2, n: 6})
		if !c {
			px.V = v1.w[1]
			e2 = q.a.V
			*px, sp[0] = sp[0], *px
		}
	}
	if !c {
		y.V = sp[1].V
		x.V, v1.a = w[0], y
		q.w = q.w
		v6 := w
		v1.a.V = v2
		q.w = v6
	} else {
		x = y
	}
	x = sp[0]
	if !c {
		v1.a = m[2]
	}
	v1.a = cell[E]{V: sp[1].V, n: 3}
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q, v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f31[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if c {
		*px = sp[0]
		*px, y = y, *px
		v1 := w[1]
		px.V = x.V
		e2 = v1
	} else {
		q = q
	}
	q.a.V = e3
	v2 := named[E]{V: q.a.V, n: 6}
	if c {
		sp[0].V = q.a.V
	} else {
		if !c {
			q = q
			change(&x, v2.V)
		}
		if !c {
			func() {
				*px = m[2]
			}()
			x = sp[0]
			y.Set(q.w[1])
		} else {
			q.a = cell[E]{V: px.V, n: 4}
		}
		v3 := x
		if c {
			func() {
				q = q
			}()
			func() {
				sp[0] = y
				x.V = (*px).V
				v4 := v2
				x = cell[E](twin[E]{V: w[0], n: 4})
				v2 = v4
			}()
			q.w = [2]E{q.w[1], v2.V}
		}
		sp[0] = v3
	}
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

func f32[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = q
	var v2 cell[E] = cell[E]{V: q.w[1], n: 7}
	v1.a.V = v2.V
	v1.a = cell[E]{V: e1, n: 7}
	if !c {
		e1 = px.V
	} else {
		if !c {
			q.w = v1.w
			v3 := v2.V
			v1.w = v1.w
			e3 = v3
		}
		e3 = v1.a.V
	}
	v1.a.V = w[0]
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2},
		ws: [][2]E{w},
		qs: []pack[E]{q, v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f33[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	*px = m[1]
	if !c {
		w, q = q.w, q
		q.w = w
		x, q.a = q.a, x
		v1 := w
		e3, e1 = e1, e3
		w = v1
	} else {
		e1 = w[1]
		if c {
			x = y
			e1 = w[1]
			v2 := named[E]{V: w[0], n: 1}
			y.V = e3
			_ = v2
		} else {
			e1 = q.a.V
		}
	}
	v3 := sp[1].V
	q.a = y
	var v4 = y
	*px = m[2]
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f34(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	var v1 cellR = x
	q.w, w = w, q.w
	for _, v2 := range w {
		q.a.V = w[1]
		w[0] = v2
	}
	y = sp[0]
	v3 := twinR{V: q.w[0], n: 4}
	var v4 = sp[1]
	q.w = q.w
	v3 = twinR{V: sp[1].V, n: 2}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1, v4},
		ts: []twinR{v3},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f35[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := []cell[E]{x, q.a}
	w = q.w
	q = q
	q.a.V = innerK(m[2])
	q.w[1] = q.w[0]
	v2 := v1[1]
	v3 := q.w[1]
	v4 := otherK(v2, q.a)
	var v5 cell[E] = v1[0]
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v2, v4, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v1},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f36(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := cellR{V: y.V, n: 6}
	q.a.V = w[0]
	q.a.V = q.w[0]
	if c {
		y.V = sp[0].V
		q.a = cellR(twinR{V: q.a.V, n: 0})
		v1.V = e2
	} else {
		y = sp[0]
		y = cellR{V: q.w[1], n: 3}
		v2 := cellR(twinR{V: q.w[1], n: 2})
		w, q.w = q.w, w
		*px = v2
	}
	v1 = *px
	var v3 []cellR = []cellR{q.a, y}
	if !c {
		q = q
		if !c {
			q = q
		}
		q.w = [2]rec{q.a.V, e3}
	}
	if !c {
		sp[0].V = sp[1].V
		sp[1].V = px.V
		x = cellR(twinR{V: e1, n: 1})
		v4 := cellR{V: y.V, n: 5}
		sp[0] = m[1]
		v1 = v4
	}
	if c {
		q = q
	}
	v3[0].V = v3[0].V
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp, v3},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f37(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	w, q.w = q.w, w
	v1 := w[0]
	x = sp[1]
	if c {
		q.w, w = w, q.w
		q = q
		v2 := *px
		sp[0] = cellA{V: q.w[1], n: 8}
		*px = v2
	} else {
		w[1] = e3
		w = w
	}
	v3 := q
	var v4 [2]int = v1
	v5 := v3.w
	v3.a = m[1]
	for i5 := 0; i5 < 2; i5++ {
		y = v3.a
		q.a = cellA{V: sp[0].V, n: 6}
		y = q.a
		v7 := namedA{V: sp[i5].V, n: 1}
		v5[i5] = e1
		_ = v7
	}
	q.a = m[2]
	return outA{
		es: [][2]int{e1, e2, e3, v1, v4},
		ps: []cellA{x, y},
		ws: [][2][2]int{w, v5},
		qs: []packA{q, v3},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f38[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = y
	if !c {
		e1 = x.V
		v1 := named[E]{V: w[0], n: 0}
		sp[1].V = px.V
		_ = v1
	} else {
		*px = y
	}
	v2 := w
	v3 := q
	v4 := cell[E](named[E]{V: q.w[0], n: 1})
	for _, v5 := range v2 {
		for _, v6 := range sp {
			v4 = m[1]
			v4 = v4
			sp[0] = v6
		}
		v2 = v2
		e1 = v5
	}
	v7 := y
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4, v7},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q, v3},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f39[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		*px, x = x, *px
		w, q.w = q.w, w
		y.V = w[0]
	} else {
		y = y
		sp[0].V = e1
	}
	if c {
		q.w = q.w
		q.a.V[0] = 86
	} else {
		e2[0] = 34
		q = q
		for _, v1 := range w {
			x.V = sp[1].V
			w[0] = v1
		}
		v2 := twin[E]{V: e2, n: 6}
		if !c {
			sp[0].V = q.a.V
			q.w = [2]E{px.V, e2}
			y, q = x, q
		} else {
			x.V, px.V = px.V, x.V
		}
		_ = v2
	}
	v3 := e1
	e1[0] = 38
	q.w = w
	v4 := q.a
	v5 := q
	x, v5.w = v5.a, w
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q, v5},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f40(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	var v1 [2]int = q.w[1]
	v2 := namedA{V: sp[0].V, n: 6}
	px.V, e3 = e3, px.V
	q = q
	for i2 := 0; i2 < 2; i2++ {
		sp[1].V = w[0]
	}
	w[1][0] = 37
	v4 := [][2]int{e2, q.a.V}
	return outA{
		es: [][2]int{e1, e2, e3, v1},
		ps: []cellA{x, y},
		ns: []namedA{v2},
		ws: [][2][2]int{w},
		qs: []packA{q},
		ses: [][][2]int{v4},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f41[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 E = w[0]
	*px = q.a
	x = *px
	if !c {
		e3[0] = 78
		sp[0].V = q.a.V
		w = q.w
	}
	px.V = (*px).V
	v2 := twin[E](*px)
	q.w[0] = e3
	for i2 := 0; i2 < 2; i2++ {
		e1[i2] = 27
		y = cell[E]{V: e3, n: 8}
	}
	v4 := named[E](v2)
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v2},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f42[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	if c {
		x = y
		v1 := w[1]
		for i1 := 0; i1 < 2; i1++ {
			e1 = sp[0].V
			sp[0].V = sp[0].V
			q.w[i1] = e2
		}
		e2 = v1
	} else {
		for _, v3 := range w {
			q = q
			x.V = sp[0].V
			e3 = v3
		}
	}
	if !c {
		x = m[2]
		e3, sp[0].V = sp[0].V, e3
	} else {
		for _, v4 := range w {
			q = q
			v5 := q
			q.a = cell[E]{V: e1, n: 2}
			q = v5
			x.V = v4
		}
		q.a, x = x, q.a
	}
	if c {
		q = q
		if c {
			w = q.w
		}
		w = q.w
		v6 := m[1]
		if !c {
			e2 = sp[0].V
			v7 := cell[E]{V: e1, n: 0}
			q.w[1] = x.V
			y = v7
		}
		q.a = v6
	}
	sp[1] = m[1]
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

func f43[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	x = y.With(y.V)
	q.w = w
	e2 = e1
	var v1 = sp[1].V
	for i1 := 0; i1 < 2; i1++ {
		w, q.w = q.w, w
		for _, v3 := range sp {
			y = otherK(*px, v3)
			q.a = v3
		}
		x = x
		v4 := q
		e2[0] += 67
		q = v4
	}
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

func f44[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	sp[1] = sp[1]
	x = cell[E](named[E]{V: e1, n: 8})
	q.a.V = q.w[1]
	y, x = x, y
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

func f45[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w = w
	var v1 []E = []E{e3, e1}
	v2 := named[E]{V: w[0], n: 3}
	var v3 E = e2
	v2 = named[E](*px)
	x.V = e2
	for i3 := 0; i3 < 2; i3++ {
		for _, v5 := range w {
			w = q.w
			v6 := twin[E]{V: v5, n: 3}
			*px = cell[E]{V: x.V, n: 4}
			_ = v6
			e3 = v5
		}
		e2 = v3
		v7 := y
		q.w = q.w
		x = v7
	}
	for i7 := 0; i7 < 2; i7++ {
		w[i7] = sp[i7].V
		sp[i7] = sp[i7]
	}
	v9 := y
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v9},
		ns: []named[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f46[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q.a.V
	v2 := &x
	sp[1].V = v1
	e1 = v2.V
	for i2 := 0; i2 < 2; i2++ {
		v1, sp[0].V = sp[0].V, v1
		v4 := inner(*v2)
		e3 = sp[0].V
		e2 = v4
	}
	q.a = pass(*px, y)
	v5 := w
	for _, v6 := range w {
		q = q
		q = q
		v7 := named[E]{V: v1, n: 0}
		w = [2]E{e1, v6}
		_ = v7
		y.V = v6
	}
	v8 := cell[E](named[E]{V: e3, n: 3})
	if c {
		e3 = e1
	}
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v8},
		ws: [][2]E{w, v5},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px, *v2},
	}
}

func f47[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x.V[0] += 42
	var v1 E = sp[1].V
	v2 := []E{x.V, e3}
	w[1] = y.V
	v3 := twin[E](named[E]{V: y.V, n: 1})
	v3.V[1] += 13
	if !c {
		x.V = sp[0].V
		e1[1] += 36
		if c {
			q = q
			y = cell[E](v3)
			w, q.w = q.w, w
		} else {
			q.a.V = e3
			w, e1 = q.w, e3
			y = cell[E](v3)
		}
		v4 := named[E]{V: e1, n: 2}
		*px = x
		_ = v4
	} else {
		if c {
			y, x = x, y
		}
		e1 = e2
	}
	x.V[0] = 53
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v2},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f48[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	q.a.V, y.V = y.V, q.a.V
	if c {
		x.V = px.V
		x.Set(y.V)
		v1 := named[E]{V: e1, n: 6}
		y = cell[E](named[E]{V: x.V, n: 3})
		_ = v1
	} else {
		func() {
			q = q
			q.a = y
			q = q
		}()
		q = pack[E]{a: *px, w: w, s: "b"}
		q.a = cell[E](named[E]{V: q.a.V, n: 7})
	}
	if c {
		q.a.V = q.a.V
	} else {
		e3 = e3
		x.Set(sp[1].V)
		v2 := q.w[0]
		w[0] = px.V
		q.w[1] = v2
	}
	v3 := &x.V
	y, q = sp[1], q
	v4 := sp[1]
	if !c {
		x.V = v4.V
		for i4 := 0; i4 < 2; i4++ {
			q.w[0] = (*px).V
			v6 := w
			*px = y
			w = v6
		}
	}
	var v7 = sp[1].V
	return out[E]{
		es: []E{e1, e2, e3, v7},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
		es2: []E{*v3},
	}
}

func f49[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := twin[E]{V: w[0], n: 3}
	for i1 := 0; i1 < 2; i1++ {
		q.a.V = e1
		*px = cell[E](named[E]{V: sp[i1].V, n: 8})
		v3 := cell[E]{V: px.V, n: 1}
		y = y
		q.a = v3
	}
	v4 := q.a.V
	v5 := q
	v6 := v5
	v7 := v5
	q.a, x = cell[E](twin[E](q.a)), y
	return out[E]{
		es: []E{e1, e2, e3, v4},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q, v5, v6, v7},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f50[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = twin[E]{V: e2, n: 8}
	for _, v2 := range w {
		x = *px
		sp[0] = cell[E]{V: e1, n: 3}
		q.a, *px = *px, q.a
		v3 := q.w[0]
		w[1] = q.w[1]
		px.V = v3
		w[1] = v2
	}
	v4 := q
	v5 := v1
	y.V = px.V
	v6 := *px
	v1 = twin[E]{V: x.V, n: 2}
	q = pack[E]{a: v4.a, w: v4.w, s: "a"}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v6},
		ts: []twin[E]{v1, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q, v4},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f51[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.a = y
	px.V = sp[0].V
	v1 := y
	for i1 := 0; i1 < 2; i1++ {
		*px = x
		q = q
		v3 := twin[E]{V: e3, n: 6}
		for _, v4 := range sp {
			w = w
			px.V = v1.V
			w[1] = innerK(v1)
			x = v4
		}
		_ = v3
	}
	v5 := named[E]{V: e3, n: 0}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ns: []named[E]{v5},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f52[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	change(&q.a, e3)
	var v1 = cell[E](twin[E]{V: e3, n: 3})
	v2 := [2]E{px.V, sp[0].V}
	var v3 cell[E] = v1
	v4 := x.V
	v5 := px.V
	v6 := named[E](sp[1])
	return out[E]{
		es: []E{e1, e2, e3, v4, v5},
		ps: []cell[E]{x, y, v1, v3},
		ns: []named[E]{v6},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f53[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		w[0] = q.a.V
		px.V = w[1]
	}
	v1 := cell[E]{V: e3, n: 7}
	x.V, w[1] = w[1], x.V
	v2 := q.a.V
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

func f54[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	sp[0] = cell[E]{V: w[0], n: 6}
	q.a, x = x, q.a
	v1 := named[E]{V: y.V, n: 1}
	x.V, w[0] = w[0], x.V
	x = x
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

func f55[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q
	sp[1] = y
	var v2 E = q.w[0]
	v3 := twin[E]{V: y.V, n: 3}
	v4 := twin[E](m[1])
	for _, v5 := range w {
		x = q.a
		v1.w[0] = v5
	}
	var v6 cell[E] = y
	var v7 = v6
	for i7 := 0; i7 < 2; i7++ {
		v1 = v1
		v1.a, q.a = q.a, v1.a
		q.w = v1.w
	}
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y, v6, v7},
		ts: []twin[E]{v3, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q, v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f56[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		q.a = q.a
		func() {
			w[1] = inner(x)
			change(&y, q.a.V)
			func() {
				y.Set(px.V)
				x = sp[1]
			}()
			v1 := twin[E]{V: e3, n: 8}
			x = sp[1]
			_ = v1
		}()
		y.V = e1
	}
	q = q
	change(&q.a, e3)
	v2 := sp[0].V
	for _, v3 := range w {
		y = sp[1]
		y.V, v3 = v3, y.V
		sp[0].V = v3
	}
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f57[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	sp[1].V[0] = 65
	if c {
		q = q
	} else {
		q.w = q.w
		sp[1] = q.a
	}
	v1 := [2]E{x.V, e3}
	q.a = cell[E](twin[E]{V: y.V, n: 4})
	x.V = q.a.V
	e1[1] = 59
	px.V[1] += 50
	if !c {
		q.w = q.w
	} else {
		for i1 := 0; i1 < 2; i1++ {
			v1[i1], q = e1, q
			func() {
				e3 = x.V
				v3 := cell[E](named[E]{V: e3, n: 5})
				sp[i1] = otherK(x, y)
				sp[i1] = v3
			}()
			x.V = e3
			v4 := cell[E]{V: e1, n: 0}
			y = m[1]
			sp[0] = v4
		}
		q = q
		y.Set(y.V)
		v5 := twin[E]{V: v1[0], n: 2}
		v1[1] = innerK(*px)
		_ = v5
	}
	var v6 twin[E] = twin[E]{V: q.w[1], n: 6}
	v7 := q.a.V
	return out[E]{
		es: []E{e1, e2, e3, v7},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v6},
		ws: [][2]E{w, v1},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f58[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.a, x = sp[0], *px
	v1 := twin[E]{V: x.V, n: 2}
	if c {
		q = q
		q.a = q.a
		q.a = x
	}
	if !c {
		q.a = x
		y = x
		v2 := named[E]{V: v1.V, n: 2}
		for i2 := 0; i2 < 2; i2++ {
			e2, w[i2] = w[i2], e2
			func() {
				func() {
					*px = *px
					change(&q.a, sp[1].V)
					x.Set(w[1])
				}()
				change(&x, q.a.V)
			}()
		}
		_ = v2
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f59[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := []E{px.V, q.w[1]}
	y.Set(e1)
	v2 := y
	v3 := e2
	x = v2
	if c {
		w = [2]E{q.w[1], y.V}
	} else {
		x = v2
		q.w = q.w
	}
	q = q
	x = cell[E](named[E]{V: sp[1].V, n: 3})
	return out[E]{
		es: []E{e1, e2, e3, v3},
		ps: []cell[E]{x, y, v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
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
	run("f0 [2]int", vA, f0[[2]int])
	run("f0 rec", vR, f0[rec])
	run("f0 duo", vD, f0[duo])
	run("f0 [2]int", vA, f0[[2]int])
	run("f1 rec", vR, f1[rec])
	run("f1 [2][2]int", vAA, f1[[2][2]int])
	run("f1 int", vI, f1[int])
	run("f1 [2]int", vA, f1[[2]int])
	run("f2 [2]int", vA, f2[[2]int])
	run("f2 rec", vR, f2[rec])
	run("f2 string", vS, f2[string])
	run("f2 [2]int", vA, f2[[2]int])
	runK("f3 [2]int", vA, f3[[2]int])
	runK("f3 duo", vD, f3[duo])
	runK("f4 [2]int", vA, f4[[2]int])
	runK("f4 duo", vD, f4[duo])
	run("f5 [2]int", vA, f5[[2]int])
	run("f5 int", vI, f5[int])
	run("f5 rec", vR, f5[rec])
	run("f5 [2]int", vA, f5[[2]int])
	runK("f6 [2]int", vA, f6[[2]int])
	runK("f6 duo", vD, f6[duo])
	runK("f7 [2]int", vA, f7[[2]int])
	runK("f7 duo", vD, f7[duo])
	runR("f8", vR, f8)
	runR("f9", vR, f9)
	runR("f10", vR, f10)
	runK("f11 [2]int", vA, f11[[2]int])
	runK("f11 duo", vD, f11[duo])
	runR("f12", vR, f12)
	run("f13 box", vB, f13[box])
	run("f13 duo", vD, f13[duo])
	run("f13 rec", vR, f13[rec])
	run("f13 [2]int", vA, f13[[2]int])
	run("f14 box", vB, f14[box])
	run("f14 [2]int", vA, f14[[2]int])
	run("f14 [2][2]int", vAA, f14[[2][2]int])
	run("f14 [2]int", vA, f14[[2]int])
	run("f15 string", vS, f15[string])
	run("f15 [2][2]int", vAA, f15[[2][2]int])
}

func part1() {
	run("f15 box", vB, f15[box])
	run("f15 [2]int", vA, f15[[2]int])
	runK("f16 [2]int", vA, f16[[2]int])
	runK("f16 duo", vD, f16[duo])
	runR("f17", vR, f17)
	run("f18 box", vB, f18[box])
	run("f18 duo", vD, f18[duo])
	run("f18 int", vI, f18[int])
	run("f18 [2]int", vA, f18[[2]int])
	runA("f19", vA, f19)
	run("f20 [2]int", vA, f20[[2]int])
	run("f20 int", vI, f20[int])
	run("f20 [2][2]int", vAA, f20[[2][2]int])
	run("f20 [2]int", vA, f20[[2]int])
	runA("f21", vA, f21)
	runK("f22 [2]int", vA, f22[[2]int])
	runK("f22 duo", vD, f22[duo])
	run("f23 int", vI, f23[int])
	run("f23 [2]int", vA, f23[[2]int])
	run("f23 string", vS, f23[string])
	run("f23 [2]int", vA, f23[[2]int])
	runA("f24", vA, f24)
	runK("f25 [2]int", vA, f25[[2]int])
	runK("f25 duo", vD, f25[duo])
	runK("f26 [2]int", vA, f26[[2]int])
	runK("f26 duo", vD, f26[duo])
	run("f27 rec", vR, f27[rec])
	run("f27 int", vI, f27[int])
	run("f27 [2]int", vA, f27[[2]int])
	run("f27 [2]int", vA, f27[[2]int])
	runK("f28 [2]int", vA, f28[[2]int])
	runK("f28 duo", vD, f28[duo])
	run("f29 string", vS, f29[string])
	run("f29 box", vB, f29[box])
	run("f29 [2]int", vA, f29[[2]int])
	run("f29 [2]int", vA, f29[[2]int])
	run("f30 string", vS, f30[string])
	run("f30 box", vB, f30[box])
	run("f30 int", vI, f30[int])
	run("f30 [2]int", vA, f30[[2]int])
}

func part2() {
	run("f31 [2]int", vA, f31[[2]int])
	run("f31 rec", vR, f31[rec])
	run("f31 int", vI, f31[int])
	run("f31 [2]int", vA, f31[[2]int])
	run("f32 box", vB, f32[box])
	run("f32 duo", vD, f32[duo])
	run("f32 string", vS, f32[string])
	run("f32 [2]int", vA, f32[[2]int])
	runK("f33 [2]int", vA, f33[[2]int])
	runK("f33 duo", vD, f33[duo])
	runR("f34", vR, f34)
	runK("f35 [2]int", vA, f35[[2]int])
	runK("f35 duo", vD, f35[duo])
	runR("f36", vR, f36)
	runA("f37", vA, f37)
	runK("f38 [2]int", vA, f38[[2]int])
	runK("f38 duo", vD, f38[duo])
	runK("f39 [2]int", vA, f39[[2]int])
	runK("f39 duo", vD, f39[duo])
	runA("f40", vA, f40)
	runK("f41 [2]int", vA, f41[[2]int])
	runK("f41 duo", vD, f41[duo])
	run("f42 [2]int", vA, f42[[2]int])
	run("f42 int", vI, f42[int])
	run("f42 [2][2]int", vAA, f42[[2][2]int])
	run("f42 [2]int", vA, f42[[2]int])
	runK("f43 [2]int", vA, f43[[2]int])
	runK("f43 duo", vD, f43[duo])
	run("f44 [2][2]int", vAA, f44[[2][2]int])
	run("f44 [2]int", vA, f44[[2]int])
	run("f44 string", vS, f44[string])
	run("f44 [2]int", vA, f44[[2]int])
	run("f45 [2][2]int", vAA, f45[[2][2]int])
	run("f45 rec", vR, f45[rec])
	run("f45 string", vS, f45[string])
	run("f45 [2]int", vA, f45[[2]int])
	run("f46 int", vI, f46[int])
	run("f46 duo", vD, f46[duo])
	run("f46 rec", vR, f46[rec])
	run("f46 [2]int", vA, f46[[2]int])
}

func part3() {
	runK("f47 [2]int", vA, f47[[2]int])
	runK("f47 duo", vD, f47[duo])
	run("f48 int", vI, f48[int])
	run("f48 duo", vD, f48[duo])
	run("f48 string", vS, f48[string])
	run("f48 [2]int", vA, f48[[2]int])
	run("f49 [2]int", vA, f49[[2]int])
	run("f49 int", vI, f49[int])
	run("f49 rec", vR, f49[rec])
	run("f49 [2]int", vA, f49[[2]int])
	runK("f50 [2]int", vA, f50[[2]int])
	runK("f50 duo", vD, f50[duo])
	runK("f51 [2]int", vA, f51[[2]int])
	runK("f51 duo", vD, f51[duo])
	run("f52 duo", vD, f52[duo])
	run("f52 rec", vR, f52[rec])
	run("f52 [2][2]int", vAA, f52[[2][2]int])
	run("f52 [2]int", vA, f52[[2]int])
	run("f53 [2][2]int", vAA, f53[[2][2]int])
	run("f53 string", vS, f53[string])
	run("f53 rec", vR, f53[rec])
	run("f53 [2]int", vA, f53[[2]int])
	run("f54 rec", vR, f54[rec])
	run("f54 int", vI, f54[int])
	run("f54 string", vS, f54[string])
	run("f54 [2]int", vA, f54[[2]int])
	runK("f55 [2]int", vA, f55[[2]int])
	runK("f55 duo", vD, f55[duo])
	run("f56 duo", vD, f56[duo])
	run("f56 box", vB, f56[box])
	run("f56 string", vS, f56[string])
	run("f56 [2]int", vA, f56[[2]int])
	runK("f57 [2]int", vA, f57[[2]int])
	runK("f57 duo", vD, f57[duo])
	run("f58 [2]int", vA, f58[[2]int])
	run("f58 duo", vD, f58[duo])
	run("f58 int", vI, f58[int])
	run("f58 [2]int", vA, f58[[2]int])
	run("f59 int", vI, f59[int])
	run("f59 box", vB, f59[box])
}

func part4() {
	run("f59 [2][2]int", vAA, f59[[2][2]int])
	run("f59 [2]int", vA, f59[[2]int])
}

func main() {
	part0()
	part1()
	part2()
	part3()
	part4()
}
