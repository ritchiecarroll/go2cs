package main

import (
	"encoding/json"
	"errors"
	"fmt"
	. "strings"

	"x1/a"
	bb "x1/b"
	"x1/shapes"
)

func init() { a.Log = append(a.Log, "main.init") }

type hid interface{ hidden() string }
type loc struct{ a.H }

func (loc) hidden() string { return "main.hidden" }

type Circle struct {
	shapes.Base
	R float64
}

func (c *Circle) Area() float64 { return shapes.Pi * c.R * c.R }

type buf struct{ n int }

func (b buf) Len() int { return b.n }

type Code = a.Code

func k(v any) string {
	switch x := v.(type) {
	case a.Code:
		return "a.Code " + x.String()
	case bb.Code:
		return "b.Code " + x.String()
	case uint16:
		return "uint16"
	case a.Box[int]:
		return "a.Box[int]"
	case bb.Box[int]:
		return "b.Box[int]"
	case *a.Err:
		return "*a.Err"
	case *bb.Err:
		return "*b.Err"
	case a.H:
		return "a.H"
	case bb.H:
		return "b.H"
	case fmt.Stringer:
		return "stringer"
	}
	return fmt.Sprintf("%T", v)
}

type lister struct{}

func (lister) List() []a.Item { return []a.Item{{"k", 1}, {Key: "z", Val: a.Bad}} }

func main() {
	fmt.Println(a.Log, a.Counter)
	fmt.Println(a.IsHidden(a.H{}), a.IsHidden(bb.H{}), a.IsHidden(bb.Wrap{}), a.IsHidden(bb.Over{}), a.IsHidden(loc{}), a.IsMixed(bb.H{}), a.IsMixed(bb.Wrap{}))
	fmt.Println(bb.IsHidden(a.H{}), bb.IsHidden(bb.H{}), bb.IsHidden(bb.Wrap{}), bb.IsHidden(bb.Over{}), bb.IsHidden(loc{}))
	var v any = loc{a.H{5}}
	h, ok := v.(hid)
	fmt.Println(ok, h.hidden(), bb.Over{}.Call())
	_, ok = any(a.H{}).(hid)
	_, ok2 := any(bb.H{}).(hid)
	fmt.Println(ok, ok2)
	fmt.Println(k(a.Bad), k(bb.Code(1)), k(a.Max), k(a.Max+1), k(a.MakeBox(1)), k(bb.Box[int]{1}), k(&a.Err{}), k(&bb.Err{}), k(a.H{}), k(bb.H{}), k(Code(0)))
	fmt.Println(any(a.H{1}) == any(bb.H{1}), any(a.Code(1)) == any(bb.Code(1)), a.H(bb.H{3}), bb.Code(a.Bad))
	fmt.Println(a.AnonLow() == bb.AnonLow(), a.MkPt(1, 2), a.MkPt(1, 2) == a.MkPt(1, 2))
	at := a.AnonT()
	var mine struct{ X, Y int } = at
	fmt.Println(at, mine == at, mine.Y)
	b := a.MakeBox("s")
	b.Set("t")
	var t1 a.T1 = b
	fmt.Printf("%v %T %T %+v %#v\n", b.Get(), t1, bb.Box[a.Code]{}, a.NewEmbed().H, a.MkPt(3, 4))
	err := a.Fail(a.Bad)
	var ae *a.Err
	var be *bb.Err
	fmt.Println(err, errors.As(err, &ae), errors.As(err, &be), errors.Is(err, a.ErrBase), a.Fail(a.OK) == nil, ae.Code)
	c := &Circle{shapes.Base{"c"}, 2}
	c.Rename("circle")
	ss := []shapes.Shape{c, shapes.Sq{shapes.Base{"sq"}, 3}, &shapes.Sq{S: 1}}
	for _, s := range ss {
		fmt.Print(s.Name(), s.Area(), " ")
	}
	fmt.Println()
	e := a.NewEmbed()
	e.Y = 50
	fmt.Println(e.Pub(), e.N, e.Pt.Y, e.Priv(), a.CallHidden(e))
	var l a.Lister = lister{}
	fmt.Println(l.List(), ToUpper(a.Name), Repeat("ab", 2), a.Big, a.F32*3, a.Big/1024, len(a.Name))
	o := a.Opts{Fn: func(s ...string) string { return Join(s, "+") }, Cb: func(i a.Item) bool { return i.Key == "k" }, Map: map[a.Code][]a.Item{a.Bad: {{"q", nil}}}}
	fmt.Println(o.Fn("x", "y"), o.Cb.Visit(a.Item{Key: "k"}), o.Cb(a.Item{}), o.Map)
	ev := shapes.Event{"e", buf{4}}
	fmt.Println(ev.Data.Len(), ev)
	fmt.Println(a.Sum(1, 2), a.Sum(a.Code(1), 1), a.Sum[bb.Code](200, 100))
	j, _ := json.Marshal(struct {
		C a.Code
		B a.Box[bb.Code]
		*shapes.Base
	}{a.Bad, a.Box[bb.Code]{2}, &shapes.Base{"L"}})
	fmt.Println(string(j))
	a := a.OK
	fmt.Println(a)
	fmt.Println(func() (r any) { defer func() { r = recover() }(); return any(bb.H{}).(interface{ Area() float64 }) }())
	fmt.Println(func() (r any) { defer func() { r = recover() }(); return any(bb.Code(1)).(Code) }())
	fmt.Println(func() (r any) { defer func() { r = recover() }(); return any(1).(hid) }())
}
