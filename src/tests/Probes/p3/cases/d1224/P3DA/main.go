package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	game "P3DA/2048"
	sevenzip "P3DA/3d-kit/7z"
	bond "P3DA/lib/007"
	"P3DA/lib/1.2/ver"
	"P3DA/lib/42wim/sig"
)

type mine struct {
	sig.Key
	n int
}

func (m mine) Sign(msg string) string { return fmt.Sprint(m.n, " ", msg, " ", m.ID) }

type meters float64

func pp(t reflect.Type) string { return strings.TrimPrefix(t.PkgPath(), "P3DA") }

func main() {
	k := sig.Key{ID: "k", Bytes: [2]byte{1, 2}}
	c := k
	c.Rotate()
	fmt.Println(1, k, c, fmt.Sprintf("%T %v", k, pp(reflect.TypeOf(k))))

	m := mine{Key: k, n: 3}
	m.Rotate()
	var s sig.Signer = m
	fmt.Println(2, sig.Use(s, "msg"), sig.Use(bond.Agent(7), "b"), m.Bytes, k.Bytes, fmt.Sprintf("%T", s))

	fmt.Println(3, sig.Sum(1, 2, 3), sig.Sum(meters(1.5), 2), sig.Sum[int]())

	p := sig.Point
	p.X = 9
	a := sig.Make(4)
	a.A++
	fmt.Println(4, p, sig.Point, a, fmt.Sprintf("%T %T", p, a))

	t := ver.New("id", "tag")
	t.Rotate()
	fmt.Println(5, t.Name(), sig.Names([]ver.Tagged{t, ver.New("x", "y")}), t, fmt.Sprintf("%T %v", t, pp(reflect.TypeOf(t))))

	r := sevenzip.Open(3)
	fmt.Println(6, len(r.Keys), sig.Use(r, "z"), fmt.Sprintf("%T %v", r, pp(reflect.TypeOf(r).Elem())))

	b := game.New()
	b.Cells[1][1] = 40
	b2 := b
	b2.Cells[0][0] = 1
	fmt.Println(7, b.Score(), b2.Score(), fmt.Sprintf("%T %v", b, pp(reflect.TypeOf(b))))

	var g sig.Grid
	g[1][0] = 5
	h := g
	h[0][0] = 6
	fmt.Println(8, g, h, sig.Table["a"][0], sig.Version, bond.Count)

	err := fmt.Errorf("wrapped: %w", sig.ErrBad)
	fmt.Println(9, err, errors.Is(err, sig.ErrBad))

	var any1 any = t
	_, isNamed := any1.(sig.Named)
	_, isSigner := any1.(sig.Signer)
	st, isStringer := any1.(fmt.Stringer)
	fmt.Println(10, isNamed, isSigner, isStringer, st)
}
