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
	for _, v1 := range sp {
		for i1 := 0; i1 < 2; i1++ {
			w = [2]E{x.V, e3}
			sp[i1].V = sp[i1].V
		}
		for i2 := 0; i2 < 2; i2++ {
			px.V = q.w[i2]
		}
		for i3 := 0; i3 < 2; i3++ {
			y.V = (*px).V
			x = q.a
			change(&x, e1)
			v5 := y.V
			w = [2]E{q.a.V, w[i3]}
			y.V = v5
		}
		x = v1
	}
	func() {
		q = q
		x = other(*px, q.a)
		v6 := twin[E]{V: px.V, n: 2}
		q.w = w
		_ = v6
	}()
	w[0], e2 = e2, w[0]
	q, x = q, q.a
	for i6 := 0; i6 < 2; i6++ {
		if !c {
			func() {
				e3 = e1
				q.a = x.With(e1)
				v8 := q
				e3 = e1
				q = v8
			}()
			q = q
			q = q
			v9 := twin[E]{V: e1, n: 4}
			sp[0] = x
			_ = v9
		}
		e2 = w[i6]
		v10 := named[E]{V: w[i6], n: 6}
		sp[0] = x
		_ = v10
	}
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

func f1(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := sp[0]
	for _, v2 := range sp {
		q = q
		*px = v2
	}
	var v3 = y
	if c {
		q.a, *px = *px, q.a
		v4 := w
		q.a = m[1]
		w = v4
	} else {
		e2 = v3.V
	}
	sp[0], y = y, sp[0]
	v5 := innerA(y)
	v6 := namedA{V: v5, n: 4}
	return outA{
		es: [][2]int{e1, e2, e3, v5},
		ps: []cellA{x, y, v1, v3},
		ns: []namedA{v6},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f2[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.a, y = passK(x, y), y
	var v1 [2]E = w
	v2 := twin[E]{V: y.V, n: 0}
	v3 := y
	x = cell[E]{V: q.w[0], n: 5}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v3},
		ts: []twin[E]{v2},
		ws: [][2]E{w, v1},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f3(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := q
	*px = *px
	var v2 = cellR(twinR{V: q.w[1], n: 4})
	v3 := y.V
	var v4 = namedR{V: y.V, n: 7}
	v5 := y
	v2.V, q.w[0] = q.w[0], v2.V
	var v6 = cellR{V: e1, n: 3}
	v7 := v4
	return outR{
		es: []rec{e1, e2, e3, v3},
		ps: []cellR{x, y, v2, v5, v6},
		ns: []namedR{v4, v7},
		ws: [][2]rec{w},
		qs: []packR{q, v1},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f4(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	for _, v1 := range sp {
		x, sp[1] = sp[1], x
		v1 = *px
		x.V, q = e2, q
		v2 := q.a
		y, v1 = v1, y
		q.a = v2
		*px = v1
	}
	w[1] = x.V
	if !c {
		if c {
			px.V = e1
		} else {
			e1 = q.a.V
		}
		*px = m[2]
	}
	q.w = q.w
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f5(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := x
	var v2 cellA = m[1]
	v1 = passA(x, *px)
	v3 := q
	if !c {
		if !c {
			q.a.V[1] += 15
			v4 := v3
			q.w[1][1] = 69
			v3 = v4
		}
		v5 := v3.a
		w = w
		x = v5
	}
	v6 := namedA{V: e3, n: 1}
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v1, v2},
		ns: []namedA{v6},
		ws: [][2][2]int{w},
		qs: []packA{q, v3},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f6(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	var v1 = cellR(namedR{V: q.a.V, n: 7})
	if !c {
		x.V = px.V
		y = v1
		v2 := namedR(*px)
		for i2 := 0; i2 < 2; i2++ {
			y.V = e1
			x = cellR(twinR{V: y.V, n: 2})
			q.a = m[2]
		}
		_ = v2
	}
	for _, v4 := range sp {
		v1 = cellR{V: px.V, n: 3}
		sp[0] = y
		y = v4
	}
	sp[1] = m[1]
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

func f7[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y.V = w[1]
	v1 := []E{sp[1].V, e1}
	sp[1].V = y.V
	var v2 = y.V
	v3 := q
	if !c {
		q = v3
	}
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q, v3},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f8(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	y = y
	for _, v1 := range sp {
		w = [2][2]int{w[1], x.V}
		*px = v1
	}
	q.a, sp[0] = sp[0], q.a
	var v2 [2]int = e3
	return outA{
		es: [][2]int{e1, e2, e3, v2},
		ps: []cellA{x, y},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f9[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 E = e3
	var v2 [2]E = q.w
	for _, v3 := range v2 {
		*px = other(sp[1], m[2])
		v2[1] = v3
	}
	if c {
		e2 = q.a.V
		q.a = q.a
		func() {
			q.a = q.a
		}()
		v4 := *px
		x = x
		sp[0] = v4
	} else {
		q = q
	}
	*px = y
	y.V = q.a.V
	y, q = *px, pack[E]{a: q.a, w: w, s: "a"}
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

func f10[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	v1 := e2
	v2 := q
	y.V, v2.w[0] = v2.w[0], y.V
	v3 := q.w[0]
	var v4 pack[E] = pack[E]{a: sp[1], w: q.w, s: "c"}
	v5 := cell[E]{V: v4.a.V, n: 3}
	v2.a.V = e2
	var v6 named[E] = named[E](twin[E]{V: e3, n: 8})
	var v7 E = v2.a.V
	return out[E]{
		es: []E{e1, e2, e3, v1, v3, v7},
		ps: []cell[E]{x, y, v5},
		ns: []named[E]{v6},
		ws: [][2]E{w},
		qs: []pack[E]{q, v2, v4},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f11(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	q.a = sp[0]
	q = q
	q.a = cellA{V: w[1], n: 2}
	v1 := *px
	var v2 = namedA{V: sp[0].V, n: 7}
	v3 := cellA{V: x.V, n: 4}
	y = v1
	v4 := q
	v1.V[0] = 15
	v5 := packA{a: sp[1], w: v4.w, s: "b"}
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v1, v3},
		ns: []namedA{v2},
		ws: [][2][2]int{w},
		qs: []packA{q, v4, v5},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f12[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := e1
	var v2 map[int]cell[E] = map[int]cell[E]{1: y, 2: cell[E](named[E]{V: e2, n: 1})}
	var v3 = e3
	v4 := cell[E](twin[E]{V: v1, n: 6})
	return out[E]{
		es: []E{e1, e2, e3, v1, v3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v2},
		ps2: []cell[E]{*px},
	}
}

func f13[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		y.V = x.V
		v1 := q.w
		sp[1].V, q.w[1] = q.w[1], sp[1].V
		w = v1
	} else {
		sp[0] = x
		e1 = q.w[1]
		q.a.V[0] = 97
		v2 := e2
		w = q.w
		w[1] = v2
	}
	px.V[1] = 49
	v3 := q.w
	e2 = sp[1].V
	q = q
	for i3 := 0; i3 < 2; i3++ {
		w = w
		v3[i3], e1 = e1, v3[i3]
	}
	for _, v5 := range w {
		x.V[1] = 65
		y.V = v5
	}
	q.a = q.a
	q.a = cell[E](twin[E]{V: w[0], n: 8})
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f14[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 = y.V
	if !c {
		w = [2]E{x.V, x.V}
		v2 := x.V
		x = cell[E](named[E]{V: y.V, n: 8})
		q.w[1] = v2
	} else {
		if !c {
			q.a = q.a
		}
		q.a = sp[1]
	}
	x = y
	var v3 = twin[E]{V: q.w[0], n: 0}
	for i3 := 0; i3 < 2; i3++ {
		func() {
			x = other(x, x)
			func() {
				q = q
				px.V = inner(x)
				func() {
					q = q
					func() {
						v3 = v3
						v5 := q
						q = q
						q = v5
					}()
					v1, w = e1, q.w
				}()
			}()
			q.w = q.w
		}()
		if !c {
			change(&q.a, e1)
		}
		*px = q.a
	}
	q.a = cell[E](named[E]{V: e2, n: 3})
	v6 := y
	v3 = twin[E]{V: q.w[0], n: 5}
	v3 = v3
	var v7 cell[E] = m[1]
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v6, v7},
		ts: []twin[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f15[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := sp[0]
	if c {
		for _, v2 := range sp {
			x.V = v2.V
			sp[0].V = px.V
			sp[1] = v2
		}
		if c {
			q = pack[E]{a: cell[E]{V: q.w[0], n: 3}, w: q.w, s: "b"}
			*px = cell[E]{V: e3, n: 8}
			e2 = e1
		}
		v3 := named[E]{V: q.a.V, n: 3}
		*px, v1 = v1, *px
		_ = v3
	}
	v4 := named[E]{V: e2, n: 0}
	var v5 = twin[E]{V: x.V, n: 6}
	if c {
		y, w = *px, q.w
	} else {
		for i5 := 0; i5 < 2; i5++ {
			v5 = v5
		}
	}
	v5 = v5
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ts: []twin[E]{v5},
		ns: []named[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f16[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := twin[E]{V: q.w[0], n: 6}
	var v2 = cell[E]{V: x.V, n: 5}
	q = q
	q = q
	v3 := m[2]
	v2 = q.a
	var v4 map[int]cell[E] = map[int]cell[E]{1: v3, 2: q.a}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2, v3},
		ts: []twin[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m, v4},
		ps2: []cell[E]{*px},
	}
}

func f17(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	x.V[1] = 57
	q.a.V = e2
	for _, v1 := range sp {
		q.a = y
		y = x
		*px = v1
	}
	v2 := namedA{V: q.a.V, n: 0}
	x.V = px.V
	for i2 := 0; i2 < 2; i2++ {
		e1, y.V = y.V, e1
		q.a.V = y.V
		v2 = v2
		v4 := q.w[i2]
		q.a.V = v2.V
		q.w[i2] = v4
	}
	for i4 := 0; i4 < 2; i4++ {
		q.a = sp[1]
	}
	sp[0] = m[1]
	v6 := namedA(y)
	v6.V[0] = 45
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y},
		ns: []namedA{v2, v6},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f18[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	if c {
		q.w = q.w
		q.a = q.a
		if !c {
			q.w = w
			v1 := twin[E]{V: e2, n: 6}
			y = sp[1]
			_ = v1
		} else {
			q.w = w
			px.V = w[1]
		}
	} else {
		e3 = e2
		v2 := sp[0]
		w[1] = x.V
		*px = v2
	}
	sp[0] = y
	if !c {
		q.w = w
		v3 := w
		q.w = w
		q.w = v3
	} else {
		x.V = e1
		q.a = *px
	}
	q = q
	var v4 twin[E] = twin[E]{V: y.V, n: 5}
	v5 := cell[E](named[E]{V: v4.V, n: 1})
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v5},
		ts: []twin[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f19[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.a, *px = *px, q.a
	q = q
	q.a, y = y, q.a
	for i0 := 0; i0 < 2; i0++ {
		for i1 := 0; i1 < 2; i1++ {
			sp[0] = *px
			sp[i0] = q.a
			v3 := q.w[i0]
			q.a = m[1]
			q.w[i0] = v3
		}
		x.V = sp[1].V
		for _, v4 := range sp {
			func() {
				q.a = cell[E](named[E]{V: e3, n: 6})
				q.a = x.With(px.V)
			}()
			x = v4.With(e1)
			v5 := twin[E]{V: v4.V, n: 4}
			y.Set(sp[0].V)
			_ = v5
			y = v4
		}
		v6 := x
		for i6 := 0; i6 < 2; i6++ {
			*px = cell[E](twin[E]{V: px.V, n: 5})
			q = q
			x.V = e1
		}
		q.a = v6
	}
	var v8 named[E] = named[E]{V: q.a.V, n: 8}
	func() {
		x = m[1]
		func() {
			y.Set(sp[1].V)
			v8.V = q.w[0]
			v9 := twin[E]{V: e2, n: 1}
			q = q
			_ = v9
		}()
		v10 := q
		x.Set(px.V)
		q = v10
	}()
	v11 := v8
	x = q.a
	v12 := q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ns: []named[E]{v8, v11},
		ws: [][2]E{w},
		qs: []pack[E]{q, v12},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f20(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	v1 := cellR{V: y.V, n: 2}
	v2 := twinR{V: q.a.V, n: 8}
	var v3 [2]rec = q.w
	if !c {
		y = cellR{V: e3, n: 7}
		for _, v4 := range w {
			q = q
			v1.V = e3
			q = q
			e1 = v4
		}
		sp[1] = *px
		v5 := q
		if c {
			sp[0] = *px
			v1 = y
		}
		q = v5
	} else {
		q = q
		v6 := q.w
		for _, v7 := range sp {
			v2 = v2
			y = y
			q.w[1] = y.V
			v8 := namedR{V: q.a.V, n: 5}
			v3[1] = x.V
			_ = v8
			v1 = v7
		}
		w = v6
	}
	if !c {
		*px = cellR{V: e3, n: 0}
		v2 = v2
		v9 := v2.V
		for i9 := 0; i9 < 2; i9++ {
			q.a = sp[i9]
			q.a = v1
			v3 = w
			v11 := namedR{V: sp[0].V, n: 6}
			y = sp[1]
			_ = v11
		}
		e2 = v9
	} else {
		v1 = cellR{V: e2, n: 6}
		q.a = cellR(v2)
	}
	q.w[1] = q.a.V
	if c {
		v3[1], x.V = x.V, v3[1]
		*px = q.a
		sp[1] = cellR{V: e3, n: 7}
	}
	v3 = w
	v12 := map[int]cellR{1: cellR(v2), 2: sp[1]}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ts: []twinR{v2},
		ws: [][2]rec{w, v3},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m, v12},
		ps2: []cellR{*px},
	}
}

func f21[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		*px = y
		v2 := q.w
		*px = x
		q.w = v2
	}
	q = q
	if c {
		*px = q.a
	} else {
		if !c {
			func() {
				q = q
				func() {
					y = sp[0]
				}()
				*px = q.a
			}()
			sp[0] = m[2]
			x = y.With(sp[1].V)
			v3 := e1
			change(&q.a, sp[0].V)
			e1 = v3
		}
		v4 := q
		q.a = q.a
		q = v4
	}
	for _, v5 := range w {
		*px, sp[1] = sp[1], *px
		*px = q.a
		sp[1].V = v5
	}
	v6 := pack[E]{a: y, w: [2]E{y.V, sp[0].V}, s: "c"}
	for _, v7 := range w {
		v6.w = [2]E{e1, v7}
		y = x
		w = q.w
		v8 := m[1]
		w[0] = v7
		y = v8
		q.w[0] = v7
	}
	v9 := v6.a.V
	v10 := sp[1].V
	y, q.a = q.a, y
	return out[E]{
		es: []E{e1, e2, e3, v9, v10},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q, v6},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f22[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = cell[E](twin[E]{V: e1, n: 3})
	q.a = x
	v1 := q
	x = v1.a.With(e1)
	v2 := w
	if !c {
		e3 = e3
		if !c {
			w[0] = e3
			x.Set(e2)
			v3 := v2[1]
			x = cell[E]{V: x.V, n: 5}
			e3 = v3
		} else {
			px.V = (*px).V
			v1.a = y
		}
		q.w[1] = px.V
		v4 := v2
		v1.w = w
		q.w = v4
	} else {
		if !c {
			v1 = v1
			q.a.V = v1.w[0]
		}
		px.V = (*px).V
		v2, q.w = q.w, v2
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q, v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f23[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		x.V = w[1]
		q.w = w
		v1 := twin[E]{V: px.V, n: 1}
		q = pack[E]{a: cell[E](named[E]{V: q.w[1], n: 6}), w: q.w, s: "c"}
		_ = v1
	}
	v2 := q.w
	v3 := sp[0].V
	e3 = w[1]
	x, *px = *px, x
	v4 := q.w[0]
	return out[E]{
		es: []E{e1, e2, e3, v3, v4},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f24(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	w = q.w
	v1 := q.w[0]
	e2 = y.V
	e1, y.V = y.V, e1
	return outR{
		es: []rec{e1, e2, e3, v1},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f25[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.a = y
	sp[0] = x
	var v1 = []E{e1, y.V}
	v2 := y
	v2 = *px
	q = q
	v3 := twin[E]{V: e3, n: 0}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2},
		ts: []twin[E]{v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f26[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		q.a.Set(px.V)
	}
	v1 := cell[E]{V: px.V, n: 5}
	if !c {
		sp[0].V = e1
		x.V = e3
		q.w = w
		v2 := cell[E]{V: w[0], n: 7}
		e1 = y.V
		sp[1] = v2
	}
	v1, w = m[1], w
	v3 := q.w
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v1},
		ws: [][2]E{w, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f27[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e2 = sp[0].V
	w, q.w = [2]E{e3, x.V}, q.w
	for i0 := 0; i0 < 2; i0++ {
		x = otherK(q.a, q.a)
		q = pack[E]{a: q.a, w: q.w, s: "c"}
		for i1 := 0; i1 < 2; i1++ {
			*px, sp[i0] = sp[i0], *px
			changeK(&y, e2)
		}
	}
	v3 := sp[1]
	var v4 = px.V
	q = q
	v3.V, q = v4, q
	var v5 = innerK(q.a)
	v6 := px.V
	e1, v3.V = v3.V, e1
	return out[E]{
		es: []E{e1, e2, e3, v4, v5, v6},
		ps: []cell[E]{x, y, v3},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f28[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	v1 := cell[E]{V: q.w[0], n: 3}
	for i1 := 0; i1 < 2; i1++ {
		*px = sp[1]
	}
	y, x = x, y
	if !c {
		q = pack[E]{a: cell[E]{V: q.a.V, n: 0}, w: q.w, s: "a"}
		q.a = *px
		q.a = cell[E]{V: q.a.V, n: 3}
	} else {
		x = *px
	}
	v1, y = m[2], v1
	x = y
	y = m[2]
	for _, v3 := range sp {
		if !c {
			q.a = sp[1]
			v4 := v1
			q = q
			*px = v4
		}
		q.a = cell[E](twin[E]{V: px.V, n: 6})
		v5 := q.w
		if c {
			x = v1
			x, q.a = q.a, x
			q = q
			v6 := e2
			q.w = w
			v1.V = v6
		}
		w = v5
		v1 = v3
	}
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

func f29[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w[0] = e2
	if c {
		q.w, w = w, q.w
		v1 := q
		x.V = w[1]
		q = v1
	} else {
		sp[0].V = q.w[0]
	}
	var v2 pack[E] = q
	var v3 = twin[E]{V: q.w[0], n: 0}
	v2.a = cell[E](twin[E](named[E]{V: e3, n: 1}))
	q = q
	v4 := v2.w
	var v5 = e2
	v5, y.V = y.V, v5
	v3 = twin[E](sp[1])
	return out[E]{
		es: []E{e1, e2, e3, v5},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v3},
		ws: [][2]E{w, v4},
		qs: []pack[E]{q, v2},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f30[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	for i0 := 0; i0 < 2; i0++ {
		q.a = q.a
		y = q.a
		v2 := q.w
		for i2 := 0; i2 < 2; i2++ {
			q.a, sp[i2] = sp[i2], q.a
			q = q
		}
		w = v2
	}
	y = sp[0]
	sp[1], x = x, sp[1]
	v4 := sp[1]
	x = v4
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f31[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y = m[2]
	if c {
		q.a = y
		q.a.V = sp[0].V
		for i0 := 0; i0 < 2; i0++ {
			q.a.V = sp[0].V
			y.V = y.V
			sp[0] = q.a
		}
	}
	var v2 = q.w
	w[1], sp[1].V = sp[1].V, w[1]
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f32[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := w
	w, q = v1, q
	v2 := q.w
	e2 = y.V
	x = cell[E](named[E]{V: q.w[1], n: 8})
	v3 := [2]E{sp[1].V, e1}
	if !c {
		*px = m[1]
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v1, v2, v3},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f33[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	w = w
	px.V[1] += 97
	sp[0] = sp[0]
	x.V, e1 = e1, x.V
	y, sp[1] = sp[1], y
	for i0 := 0; i0 < 2; i0++ {
		x.V = e3
		for i1 := 0; i1 < 2; i1++ {
			e1, w = q.a.V, q.w
			q.a.V = q.w[i0]
			w = w
		}
		q.a.V = e1
		v3 := q.w
		e3 = q.a.V
		q.w = v3
	}
	var v4 []E = []E{e2, e1}
	q, x = pack[E]{a: q.a, w: q.w, s: "b"}, q.a
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v4},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f34[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y.V, x = x.V, *px
	q = q
	x = x
	for i0 := 0; i0 < 2; i0++ {
		w = [2]E{px.V, sp[0].V}
		q = pack[E]{a: cell[E]{V: px.V, n: 3}, w: q.w, s: "a"}
		v2 := m[1]
		for i2 := 0; i2 < 2; i2++ {
			w[0] = q.a.V
			y = m[1]
		}
		y = v2
	}
	sp[1].V[1] = 67
	v4 := cell[E]{V: e1, n: 3}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f35[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	e3 = e3
	*px = x
	sp[1] = cell[E]{V: q.a.V, n: 3}
	q.a.V = y.V
	v1 := q
	e1 = x.V
	v2 := y
	v2 = cell[E](twin[E]{V: v1.w[1], n: 0})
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

func f36[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := q.w[1]
	v2 := named[E](twin[E]{V: q.a.V, n: 6})
	var v3 cell[E] = y
	x.V = q.w[0]
	v2 = named[E](y)
	v4 := twin[E]{V: e1, n: 5}
	v5 := pack[E]{a: q.a, w: q.w, s: "c"}
	if c {
		v2 = named[E]{V: v5.w[1], n: 7}
	}
	v6 := v4
	v7 := q.a
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v3, v7},
		ts: []twin[E]{v4, v6},
		ns: []named[E]{v2},
		ws: [][2]E{w},
		qs: []pack[E]{q, v5},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f37(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	y = x
	var v1 = y.V
	var v2 packA = q
	if c {
		v2.w[1][1] += 61
	}
	q = q
	v3 := y.V
	y.V = x.V
	q = v2
	q.a.V = e3
	v4 := cellA(twinA{V: px.V, n: 2})
	return outA{
		es: [][2]int{e1, e2, e3, v1, v3},
		ps: []cellA{x, y, v4},
		ws: [][2][2]int{w},
		qs: []packA{q, v2},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f38(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	if c {
		for i0 := 0; i0 < 2; i0++ {
			e3 = sp[0].V
			sp[1].V[1] = 31
		}
		for _, v2 := range sp {
			v2.V = sp[0].V
			y = v2
		}
		v3 := namedA{V: w[0], n: 1}
		y = q.a
		_ = v3
	}
	if c {
		w[0] = e1
		if c {
			q.w = q.w
			w[1] = px.V
			q = q
			v4 := y
			y.V = q.a.V
			q.a = v4
		}
	} else {
		sp[0].V = e2
		q = q
		sp[0] = m[1]
		v5 := namedA{V: y.V, n: 0}
		x = sp[0]
		_ = v5
	}
	if c {
		x = m[2]
	} else {
		sp[0] = y
		y.V = y.V
		*px = cellA(namedA{V: w[1], n: 3})
		v6 := px.V
		e1 = w[0]
		e2 = v6
	}
	v7 := q
	px.V[0] += 63
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y},
		ws: [][2][2]int{w},
		qs: []packA{q, v7},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f39[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	*px, q.a = q.a, *px
	sp[1] = cell[E]{V: w[1], n: 8}
	y.V = e3
	for _, v1 := range w {
		sp[1] = q.a
		x = *px
		y.V = v1
	}
	v2 := sp[1].V
	v3 := q
	*px = x
	var v4 = twin[E](named[E]{V: q.w[1], n: 0})
	return out[E]{
		es: []E{e1, e2, e3, v2},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v4},
		ws: [][2]E{w},
		qs: []pack[E]{q, v3},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f40[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := []cell[E]{q.a, cell[E](named[E]{V: e2, n: 8})}
	*px = cell[E](named[E]{V: q.w[1], n: 6})
	px.V, q.w[0] = q.w[0], px.V
	x = cell[E]{V: q.w[0], n: 0}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp, v1},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f41[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := e1
	for i1 := 0; i1 < 2; i1++ {
		for i2 := 0; i2 < 2; i2++ {
			y = cell[E](named[E]{V: y.V, n: 3})
			v4 := twin[E](x)
			q.a = q.a
			_ = v4
		}
		for i4 := 0; i4 < 2; i4++ {
			sp[0] = q.a
			x = cell[E](named[E]{V: v1, n: 6})
		}
	}
	if c {
		w = w
		if !c {
			w[0], x.V = x.V, w[1]
			q = q
			q = q
			v6 := q.w
			x = *px
			w = v6
		}
	}
	x = cell[E]{V: v1, n: 7}
	for i6 := 0; i6 < 2; i6++ {
		e1 = px.V
		sp[0], x = x, sp[0]
		v8 := named[E]{V: e1, n: 7}
		w[1] = y.V
		_ = v8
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

func f42(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	v1 := map[int]cellA{1: sp[0], 2: sp[0]}
	for _, v2 := range w {
		q.a.V[0] += 64
		sp[1].V = v2
	}
	v3 := &q
	var v4 []cellA = []cellA{cellA{V: sp[1].V, n: 0}, q.a}
	v5 := q
	v6 := namedA{V: w[1], n: 8}
	v6.V = w[0]
	*px = v3.a
	q.a.V = y.V
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y},
		ns: []namedA{v6},
		ws: [][2][2]int{w},
		qs: []packA{q, v5},
		sps: [][]cellA{sp, v4},
		ms: []map[int]cellA{m, v1},
		ps2: []cellA{*px},
		qs2: []packA{*v3},
	}
}

func f43(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	q = q
	sp[1] = m[1]
	v1 := namedA{V: sp[1].V, n: 7}
	x, q = y, q
	v2 := cellA{V: sp[1].V, n: 6}
	sp[0].V[1] = 90
	return outA{
		es: [][2]int{e1, e2, e3},
		ps: []cellA{x, y, v2},
		ns: []namedA{v1},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f44[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	*px = q.a
	if c {
		q.w = q.w
		q.w = w
		if !c {
			y = q.a
			v1 := twin[E](named[E]{V: sp[1].V, n: 5})
			w = q.w
			_ = v1
		}
		v2 := [2]E{px.V, px.V}
		q = q
		w = v2
	}
	for i2 := 0; i2 < 2; i2++ {
		q.w = [2]E{e1, q.w[0]}
	}
	v4 := e1
	sp[0] = *px
	y = q.a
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

func f45[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q.w = q.w
	var v1 named[E] = named[E]{V: e3, n: 6}
	e2 = y.V
	if !c {
		sp[0] = sp[0]
		if !c {
			func() {
				e3 = q.a.V
				q.w = w
				x.V = (*px).V
			}()
			v2 := q
			y = y.With(e1)
			q = v2
		}
	} else {
		q.w[0] = y.V
	}
	x, *px = *px, x
	v3 := q.a
	if !c {
		x = cell[E](twin[E]{V: v3.V, n: 8})
	} else {
		e2 = e1
		y.V = q.w[0]
	}
	w[1] = (*px).V
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v3},
		ns: []named[E]{v1},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f46[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	var v1 named[E] = named[E]{V: w[0], n: 1}
	e1 = v1.V
	e2[0] = 40
	sp[1].V = sp[0].V
	if c {
		q.w = w
	}
	v1 = v1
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

func f47[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x = *px
	q = q
	for i0 := 0; i0 < 2; i0++ {
		if !c {
			*px = *px
			v2 := q.w
			q = q
			w = v2
		} else {
			e2 = e3
			x.Set(w[0])
		}
	}
	x.V = e3
	x.V = w[1]
	y.V, w = w[1], q.w
	w[0] = inner(m[1])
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

func f48(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	y.V = w[1]
	q.a.V = e2
	x, y = y, x
	for i0 := 0; i0 < 2; i0++ {
		*px = m[1]
		e3 = x.V
		v2 := twinR{V: q.w[i0], n: 8}
		y = m[2]
		_ = v2
	}
	for i2 := 0; i2 < 2; i2++ {
		x = *px
		v4 := twinR{V: q.a.V, n: 5}
		q = packR{a: cellR(namedR{V: q.w[0], n: 3}), w: w, s: "c"}
		_ = v4
	}
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y},
		ws: [][2]rec{w},
		qs: []packR{q},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
	}
}

func f49[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := cell[E](twin[E]{V: w[1], n: 6})
	y.Set(q.a.V)
	sp[0], q.a = q.a, sp[0]
	q = q
	v1.V, q.w = q.w[0], q.w
	func() {
		e3, q.w = px.V, q.w
	}()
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

func f50[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	v1 := y.V
	if !c {
		q = q
		if !c {
			w = w
			w = [2]E{x.V, sp[1].V}
			func() {
				y = x
				sp[1] = x
				change(&x, sp[1].V)
				v2 := twin[E]{V: sp[0].V, n: 0}
				sp[1], x = x, sp[1]
				_ = v2
			}()
			v3 := q
			y = y
			q = v3
		}
		q = q
	}
	y = sp[1]
	v4 := named[E](cell[E](twin[E]{V: q.w[1], n: 3}))
	v5 := named[E](twin[E]{V: e2, n: 6})
	v6 := q.a
	q.w = [2]E{q.w[0], q.a.V}
	v7 := q
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y, v6},
		ns: []named[E]{v4, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q, v7},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f51[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	q = q
	v1 := y.V
	q = q
	sp[1] = pass(x, y)
	v2 := &x
	if c {
		v1, q.a = e3, other(q.a, m[2])
		if !c {
			x = cell[E]{V: e2, n: 0}
			change(&q.a, x.V)
		}
		if c {
			change(&x, v2.V)
			q.w = q.w
			func() {
				q = q
				func() {
					q.w = w
					q.a, y = y, q.a
					func() {
						sp[0].V = y.V
					}()
				}()
				*v2 = q.a
			}()
			v3 := named[E]{V: q.w[1], n: 2}
			func() {
				w = q.w
				e1 = x.V
				v4 := pack[E]{a: cell[E]{V: w[0], n: 8}, w: [2]E{q.w[1], y.V}, s: "a"}
				q.w = q.w
				q = v4
			}()
			_ = v3
		} else {
			q = q
			sp[0].V = (*v2).V
			v5 := named[E]{V: sp[1].V, n: 8}
			q.a.Set(e1)
			_ = v5
		}
		v6 := twin[E]{V: e1, n: 4}
		px.V = e2
		_ = v6
	} else {
		px.V = v2.V
		x.V = y.V
	}
	q.a = sp[0]
	v1 = px.V
	var v7 = q.w
	return out[E]{
		es: []E{e1, e2, e3, v1},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v7},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px, *v2},
	}
}

func f52[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	x.V[1] += 48
	q = q
	v1 := q.w
	changeK(&x, sp[1].V)
	v2 := v1
	sp[0].V = e1
	v3 := &q
	sp[1].V, v1[1] = v1[1], sp[1].V
	e3[0] += 59
	e3 = q.a.V
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ws: [][2]E{w, v1, v2},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
		qs2: []pack[E]{*v3},
	}
}

func f53[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		sp[0], y = y, sp[0]
	} else {
		x = *px
		q.w[0] = q.a.V
	}
	v1 := []E{x.V, e3}
	var v2 = q.a
	w[1] = w[1]
	q.w = q.w
	for _, v3 := range v1 {
		w, q.w = q.w, w
		sp[1].V = v3
	}
	v4 := &q
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v2},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		ses: [][]E{v1},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
		qs2: []pack[E]{*v4},
	}
}

func f54[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	y = m[2]
	for i0 := 0; i0 < 2; i0++ {
		q.w = w
		for i1 := 0; i1 < 2; i1++ {
			*px = q.a
			q.a = q.a
			v3 := sp[i0].V
			w[1], y = e2, y
			q.a.V = v3
		}
	}
	for i3 := 0; i3 < 2; i3++ {
		q.w[1] = inner(*px)
		x = cell[E](named[E]{V: q.a.V, n: 0})
		sp[0] = cell[E]{V: sp[1].V, n: 3}
	}
	v5 := twin[E]{V: q.w[0], n: 3}
	v6 := v5
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y},
		ts: []twin[E]{v5, v6},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f55[E ~[2]int](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	w = w
	y.V[0] = 74
	x.V = e3
	*px, q.a = q.a, *px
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

func f56(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	var v1 [2][2]int = [2][2]int{e3, y.V}
	var v2 cellA = cellA(namedA{V: e2, n: 0})
	for _, v3 := range sp {
		sp[0] = cellA(namedA{V: y.V, n: 4})
		v3 = m[2]
		v4 := w
		v2 = cellA{V: q.w[1], n: 0}
		w = v4
		y = v3
	}
	v1 = q.w
	v5 := v2.V
	var v6 cellA = x
	var v7 = v2.V
	for i7 := 0; i7 < 2; i7++ {
		q.a = q.a
	}
	return outA{
		es: [][2]int{e1, e2, e3, v5, v7},
		ps: []cellA{x, y, v2, v6},
		ws: [][2][2]int{w, v1},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f57[E any](e1, e2, e3 E, x, y cell[E], q pack[E], w [2]E, sp []cell[E], m map[int]cell[E], px *cell[E], c bool) out[E] {
	if !c {
		sp[0] = cell[E]{V: x.V, n: 4}
		for _, v1 := range sp {
			x, q = y, q
			q = q
			v2 := w
			q.w = w
			q.w = v2
			*px = v1
		}
		v3 := q
		w[1] = e3
		q = v3
	}
	sp[1] = q.a
	sp[0].V = y.V
	y.V = px.V
	w = [2]E{px.V, q.w[0]}
	v4 := m[2]
	var v5 cell[E] = cell[E](named[E]{V: y.V, n: 2})
	if !c {
		if !c {
			px.V, e3 = e3, px.V
			q = q
			q.a = cell[E](twin[E]{V: e3, n: 5})
		}
		q.a = *px
	}
	return out[E]{
		es: []E{e1, e2, e3},
		ps: []cell[E]{x, y, v4, v5},
		ws: [][2]E{w},
		qs: []pack[E]{q},
		sps: [][]cell[E]{sp},
		ms: []map[int]cell[E]{m},
		ps2: []cell[E]{*px},
	}
}

func f58(e1, e2, e3 [2]int, x, y cellA, q packA, w [2][2]int, sp []cellA, m map[int]cellA, px *cellA, c bool) outA {
	sp[1].V, w[0] = w[0], sp[1].V
	q.a = cellA{V: sp[1].V, n: 3}
	var v1 = innerA(*px)
	x.V = e2
	q.a = cellA(namedA{V: x.V, n: 2})
	v2 := *px
	return outA{
		es: [][2]int{e1, e2, e3, v1},
		ps: []cellA{x, y, v2},
		ws: [][2][2]int{w},
		qs: []packA{q},
		sps: [][]cellA{sp},
		ms: []map[int]cellA{m},
		ps2: []cellA{*px},
	}
}

func f59(e1, e2, e3 rec, x, y cellR, q packR, w [2]rec, sp []cellR, m map[int]cellR, px *cellR, c bool) outR {
	q.a = cellR(namedR{V: px.V, n: 6})
	v1 := *px
	var v2 = q
	v2.a = cellR(twinR{V: e1, n: 4})
	return outR{
		es: []rec{e1, e2, e3},
		ps: []cellR{x, y, v1},
		ws: [][2]rec{w},
		qs: []packR{q, v2},
		sps: [][]cellR{sp},
		ms: []map[int]cellR{m},
		ps2: []cellR{*px},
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
	run("f0 [2][2]int", vAA, f0[[2][2]int])
	run("f0 int", vI, f0[int])
	run("f0 string", vS, f0[string])
	run("f0 [2]int", vA, f0[[2]int])
	runA("f1", vA, f1)
	runK("f2 [2]int", vA, f2[[2]int])
	runK("f2 duo", vD, f2[duo])
	runR("f3", vR, f3)
	runR("f4", vR, f4)
	runA("f5", vA, f5)
	runR("f6", vR, f6)
	run("f7 [2][2]int", vAA, f7[[2][2]int])
	run("f7 [2]int", vA, f7[[2]int])
	run("f7 int", vI, f7[int])
	run("f7 [2]int", vA, f7[[2]int])
	runA("f8", vA, f8)
	run("f9 box", vB, f9[box])
	run("f9 rec", vR, f9[rec])
	run("f9 string", vS, f9[string])
	run("f9 [2]int", vA, f9[[2]int])
	run("f10 int", vI, f10[int])
	run("f10 rec", vR, f10[rec])
	run("f10 [2]int", vA, f10[[2]int])
	run("f10 [2]int", vA, f10[[2]int])
	runA("f11", vA, f11)
	runK("f12 [2]int", vA, f12[[2]int])
	runK("f12 duo", vD, f12[duo])
	runK("f13 [2]int", vA, f13[[2]int])
	runK("f13 duo", vD, f13[duo])
	run("f14 duo", vD, f14[duo])
	run("f14 string", vS, f14[string])
	run("f14 [2]int", vA, f14[[2]int])
	run("f14 [2]int", vA, f14[[2]int])
	run("f15 [2]int", vA, f15[[2]int])
	run("f15 [2][2]int", vAA, f15[[2][2]int])
	run("f15 box", vB, f15[box])
	run("f15 [2]int", vA, f15[[2]int])
	runK("f16 [2]int", vA, f16[[2]int])
	runK("f16 duo", vD, f16[duo])
	runA("f17", vA, f17)
}

func part1() {
	run("f18 rec", vR, f18[rec])
	run("f18 string", vS, f18[string])
	run("f18 duo", vD, f18[duo])
	run("f18 [2]int", vA, f18[[2]int])
	run("f19 int", vI, f19[int])
	run("f19 duo", vD, f19[duo])
	run("f19 [2][2]int", vAA, f19[[2][2]int])
	run("f19 [2]int", vA, f19[[2]int])
	runR("f20", vR, f20)
	run("f21 rec", vR, f21[rec])
	run("f21 duo", vD, f21[duo])
	run("f21 int", vI, f21[int])
	run("f21 [2]int", vA, f21[[2]int])
	run("f22 [2][2]int", vAA, f22[[2][2]int])
	run("f22 int", vI, f22[int])
	run("f22 rec", vR, f22[rec])
	run("f22 [2]int", vA, f22[[2]int])
	run("f23 rec", vR, f23[rec])
	run("f23 [2]int", vA, f23[[2]int])
	run("f23 int", vI, f23[int])
	run("f23 [2]int", vA, f23[[2]int])
	runR("f24", vR, f24)
	runK("f25 [2]int", vA, f25[[2]int])
	runK("f25 duo", vD, f25[duo])
	run("f26 rec", vR, f26[rec])
	run("f26 string", vS, f26[string])
	run("f26 box", vB, f26[box])
	run("f26 [2]int", vA, f26[[2]int])
	runK("f27 [2]int", vA, f27[[2]int])
	runK("f27 duo", vD, f27[duo])
	run("f28 [2]int", vA, f28[[2]int])
	run("f28 [2][2]int", vAA, f28[[2][2]int])
	run("f28 int", vI, f28[int])
	run("f28 [2]int", vA, f28[[2]int])
	run("f29 int", vI, f29[int])
	run("f29 duo", vD, f29[duo])
	run("f29 [2]int", vA, f29[[2]int])
	run("f29 [2]int", vA, f29[[2]int])
	runK("f30 [2]int", vA, f30[[2]int])
	runK("f30 duo", vD, f30[duo])
}

func part2() {
	runK("f31 [2]int", vA, f31[[2]int])
	runK("f31 duo", vD, f31[duo])
	run("f32 [2]int", vA, f32[[2]int])
	run("f32 [2][2]int", vAA, f32[[2][2]int])
	run("f32 string", vS, f32[string])
	run("f32 [2]int", vA, f32[[2]int])
	runK("f33 [2]int", vA, f33[[2]int])
	runK("f33 duo", vD, f33[duo])
	runK("f34 [2]int", vA, f34[[2]int])
	runK("f34 duo", vD, f34[duo])
	run("f35 duo", vD, f35[duo])
	run("f35 [2]int", vA, f35[[2]int])
	run("f35 rec", vR, f35[rec])
	run("f35 [2]int", vA, f35[[2]int])
	runK("f36 [2]int", vA, f36[[2]int])
	runK("f36 duo", vD, f36[duo])
	runA("f37", vA, f37)
	runA("f38", vA, f38)
	run("f39 box", vB, f39[box])
	run("f39 string", vS, f39[string])
	run("f39 int", vI, f39[int])
	run("f39 [2]int", vA, f39[[2]int])
	run("f40 string", vS, f40[string])
	run("f40 rec", vR, f40[rec])
	run("f40 [2][2]int", vAA, f40[[2][2]int])
	run("f40 [2]int", vA, f40[[2]int])
	run("f41 int", vI, f41[int])
	run("f41 box", vB, f41[box])
	run("f41 [2]int", vA, f41[[2]int])
	run("f41 [2]int", vA, f41[[2]int])
	runA("f42", vA, f42)
	runA("f43", vA, f43)
	run("f44 int", vI, f44[int])
	run("f44 [2]int", vA, f44[[2]int])
	run("f44 string", vS, f44[string])
	run("f44 [2]int", vA, f44[[2]int])
	run("f45 duo", vD, f45[duo])
	run("f45 [2]int", vA, f45[[2]int])
	run("f45 int", vI, f45[int])
	run("f45 [2]int", vA, f45[[2]int])
}

func part3() {
	runK("f46 [2]int", vA, f46[[2]int])
	runK("f46 duo", vD, f46[duo])
	run("f47 box", vB, f47[box])
	run("f47 duo", vD, f47[duo])
	run("f47 int", vI, f47[int])
	run("f47 [2]int", vA, f47[[2]int])
	runR("f48", vR, f48)
	run("f49 int", vI, f49[int])
	run("f49 rec", vR, f49[rec])
	run("f49 box", vB, f49[box])
	run("f49 [2]int", vA, f49[[2]int])
	run("f50 int", vI, f50[int])
	run("f50 box", vB, f50[box])
	run("f50 string", vS, f50[string])
	run("f50 [2]int", vA, f50[[2]int])
	run("f51 duo", vD, f51[duo])
	run("f51 int", vI, f51[int])
	run("f51 rec", vR, f51[rec])
	run("f51 [2]int", vA, f51[[2]int])
	runK("f52 [2]int", vA, f52[[2]int])
	runK("f52 duo", vD, f52[duo])
	runK("f53 [2]int", vA, f53[[2]int])
	runK("f53 duo", vD, f53[duo])
	run("f54 duo", vD, f54[duo])
	run("f54 [2]int", vA, f54[[2]int])
	run("f54 int", vI, f54[int])
	run("f54 [2]int", vA, f54[[2]int])
	runK("f55 [2]int", vA, f55[[2]int])
	runK("f55 duo", vD, f55[duo])
	runA("f56", vA, f56)
	run("f57 rec", vR, f57[rec])
	run("f57 [2]int", vA, f57[[2]int])
	run("f57 box", vB, f57[box])
	run("f57 [2]int", vA, f57[[2]int])
	runA("f58", vA, f58)
	runR("f59", vR, f59)
}

func main() {
	part0()
	part1()
	part2()
	part3()
}
