package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type Arr [2]int
type Rec struct {
	a [2]int
	s string
}
type Wrap struct{ Rec }
type Deep struct {
	w  [2]Wrap
	m  map[string]Rec
	fn func() [2]int
	i  any
}
type Keeper struct{ got []any }

func (k *Keeper) Keep(v any)       { k.got = append(k.got, v) }
func (k *Keeper) Keepv(vs ...any)  { k.got = append(k.got, vs...) }

type IK interface {
	Keep(any)
	Keepv(...any)
}

var kept []any

func keep(v any)          { kept = append(kept, v) }
func keepv(vs ...any)     { kept = append(kept, vs...) }
func retAny(a [2]int) any { return a }
func retIface(r *Rec) fmt.Stringer { return *r }
func (r Rec) String() string { return fmt.Sprint(r.a, r.s) }
func genKeep[T any](v T) any { return v }
func named(a [2]int) (r Rec) { r.a = a; return }
func modify(r Rec) (Rec, int) { r.a[0]++; return r, r.a[0] }
func ptrTo[T any](v T) *T { return &v }

type Opt func(*Rec)

func WithA(a [2]int) Opt { return func(r *Rec) { r.a = a } }

type Matrix [2][2]float64

func (m Matrix) Mul(o Matrix) (r Matrix) {
	for i := range m {
		for j := range o {
			for k := range m[i] {
				r[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return
}
func (m Matrix) T() Matrix { m[0][1], m[1][0] = m[1][0], m[0][1]; return m }

type State struct {
	board [3][3]rune
	turn  int
}

func (s State) Play(r, c int) State { s.board[r][c] = 'X'; s.turn++; return s }

func main() {
	a := [2]int{1, 2}
	r := Rec{a, "r"}
	w := Wrap{r}
	keep(a)
	keep(r)
	keep(w)
	keepv(a, r, w)
	k := &Keeper{}
	k.Keep(a)
	k.Keepv(r, w)
	var ik IK = k
	ik.Keep(a)
	ik.Keepv(a, r)
	fv := keep
	fv(a)
	kv := k.Keep
	kv(r)
	x := retAny(a)
	st := retIface(&r)
	g := genKeep(a)
	g2 := genKeep(r)
	pt := ptrTo(a)
	pr := ptrTo(r)
	sl := []any{a, r, w, &a}
	mp := map[string]any{"a": a, "r": r}
	var e1 any = a
	e2 := any(r)
	var es fmt.Stringer = r
	var arrAny [2]any
	arrAny[0] = a
	arrAny[1] = r
	sd := struct{ v any }{a}
	ch := make(chan any, 2)
	ch <- a
	ch <- r
	fa := func() any { return a }
	d := Deep{w: [2]Wrap{w, w}, m: map[string]Rec{"r": r}, fn: func() [2]int { return a }, i: r}
	a[0], r.a[0], w.a[0] = 100, 200, 300
	fmt.Println("01", kept)
	fmt.Println("02", k.got)
	fmt.Println("03", x, st, g, g2, *pt, *pr)
	fmt.Println("04", sl[:3], *sl[3].(*[2]int), mp)
	fmt.Println("05", e1, e2, es, arrAny, sd, <-ch, <-ch, fa())
	fmt.Println("06", d.w, d.m, d.fn(), d.i)
	d2 := d
	d2.w[0].a[0] = 5
	d2.m["r"] = Rec{}
	fmt.Println("07", d.w, d.m)
	o := WithA(a)
	a[1] = 7
	var ro Rec
	o(&ro)
	ro.a[0]++
	var ro2 Rec
	o(&ro2)
	fmt.Println("08", ro, ro2)
	m1, n1 := modify(r)
	fmt.Println("09", r, m1, n1)
	r, n1 = modify(r)
	fmt.Println("10", r, n1)
	m := Matrix{{1, 2}, {3, 4}}
	t := m.T()
	m2 := m.Mul(t)
	m = m.Mul(m)
	fmt.Println("11", m, t, m2)
	s0 := State{}
	s1 := s0.Play(1, 1)
	s2 := s1.Play(0, 0)
	seen := map[State]bool{s0: true, s1: true}
	fmt.Println("12", s0.turn, s1.board[1][1], s2.board[0][0], s1.board[0][0], seen[s1], seen[s2], seen[s0.Play(1, 1)], len(seen))
	seen[s2] = true
	s2.board[2][2] = 'Z'
	fmt.Println("13", seen[s2], len(seen))
	// library copies
	recs := []Rec{{a, "1"}, {[2]int{5, 5}, "2"}}
	cl := slices.Clone(recs)
	cl[0].a[0] = -1
	fmt.Println("14", recs, cl)
	mc := maps.Clone(map[string]Rec{"x": recs[0]})
	mv := mc["x"]
	mv.a[0] = -2
	fmt.Println("15", mc, recs[0])
	ins := slices.Insert(recs, 1, recs[0])
	ins[1].a[1] = -3
	fmt.Println("16", ins, recs)
	del := slices.Delete(ins, 0, 1)
	del[0].a[0] = 8
	fmt.Println("17", del, ins)
	rp := slices.Repeat(recs[:1], 2)
	rp[0].a[0] = 9
	fmt.Println("18", rp)
	cc := slices.Concat(recs, recs)
	cc[0].a[0] = 10
	fmt.Println("19", cc, recs)
	idx := slices.IndexFunc(recs, func(r Rec) bool { r.a[0] = 0; return r.s == "2" })
	fmt.Println("20", idx, recs, slices.Contains(recs, recs[1]), slices.Index(recs, Rec{}))
	mx := slices.MaxFunc(recs, func(a, b Rec) int { return a.a[0] - b.a[0] })
	mx.a[0] = 999
	fmt.Println("21", mx, recs)
	for i, v := range slices.Backward(recs) {
		v.a[0] = i
	}
	fmt.Println("22", recs)
	ks := slices.Collect(maps.Values(map[int]Rec{1: recs[0]}))
	ks[0].a[0] = 3
	fmt.Println("23", ks, recs)
	// reflect
	rv := reflect.ValueOf(&r).Elem()
	rv.Field(0)
	rc := rv.Interface().(Rec)
	rc.a[0] = 1
	fmt.Println("24", r, rc)
	type pub struct{ A [2]int; B []int; C map[string][2]int; D *[2]int }
	p1 := pub{A: a, B: []int{1}, C: map[string][2]int{"k": a}, D: &a}
	b, err := json.Marshal(p1)
	fmt.Println("25", string(b), err)
	var p2 pub
	err = json.Unmarshal(b, &p2)
	p2.A[0]++
	fmt.Println("26", p2.A, p2.B, p2.C, *p2.D, err, reflect.DeepEqual(p1, p2))
	ra := reflect.ValueOf(&p1).Elem().Field(0)
	cp := ra.Interface().([2]int)
	ra.Index(0).SetInt(77)
	fmt.Println("27", p1.A, cp)
	ra.Set(reflect.ValueOf([2]int{6, 6}))
	pa := &p1.A[0]
	ra.Set(reflect.ValueOf([2]int{7, 7}))
	fmt.Println("28", p1.A, *pa)
	sw := reflect.Swapper(recs)
	psw := recs[0].a[:]
	sw(0, 1)
	psw[0] = 4242
	fmt.Println("29", recs)
	fmt.Println("30", strings.Repeat("=", 3), reflect.DeepEqual([2]int{1}, [2]int{1, 0}), reflect.DeepEqual(Arr{1}, [2]int{1}))
	ar := Arr{1, 2}
	ar2 := [2]int(ar)
	ar2[0] = 5
	ar3 := Arr(ar2)
	ar3[1] = 6
	fmt.Println("31", ar, ar2, ar3, ar == [2]int{1, 2}, any(ar) == any([2]int{1, 2}))
	fmt.Printf("32 %v %+v %#v %T\n", w, w, ar, w)
	var anyArr any = &a
	anyArr.(*[2]int)[0] = 31
	fmt.Println("33", a)
	fields := []struct {
		n string
		v [2]int
	}{{"a", a}, {"b", ar}}
	for _, f := range fields {
		f.v[0] = 0
		defer func() { fmt.Println("d", f.n, f.v, a) }()
	}
	a[1] = 0
	fmt.Println("34", fields)
	func() {
		defer func() {
			v := recover().([2]int)
			fmt.Println("35", v, a)
		}()
		defer func() { a[0] = -9 }()
		panic(a)
	}()
}
