package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Num int

func (n *Num) Set(s string) { *n = Num(len(s)) }

// Inline idiom type; no method selects through PT.
type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

func (t Tagged[T, PT]) Size() int { return 1 }

func (t *Tagged[T, PT]) Ptr() PT { return &t.v }

// A receiver that renames the type's parameters.
func (t *Tagged[A, B]) Ptr2() B { return &t.v }

func (t Tagged[A, B]) Val() A { return t.v }

// The erased parameter in the middle of three.
type Tri[T any, PT interface {
	*T
	Set(string)
}, U any] struct {
	v T
	u U
}

func (t *Tri[T, PT, U]) Ptr() PT { return &t.v }

func (t Tri[T, PT, U]) Other() U { return t.u }

// A named constraint, no method selecting through PT.
type Setter[T any] interface {
	*T
	Set(string)
}

type Plain[T any, PT Setter[T]] struct{ v T }

func (p *Plain[T, PT]) Ptr() PT { return &p.v }

// The type as a field, a parameter, a result, an element and an embed.
type holder struct {
	t  Tagged[Label, *Label]
	ts []Tagged[Num, *Num]
}

type wrap struct{ Tagged[Label, *Label] }

func pass(t Tagged[Label, *Label]) Tagged[Label, *Label] { return t }

type TL = Tagged[Label, *Label]

// A literal written inside a generic function, over its own parameters.
func build[T any, PT interface {
	*T
	Set(string)
}](v T) Tagged[T, PT] {
	return Tagged[T, PT]{v: v}
}

func main() {
	tg := Tagged[Label, *Label]{v: Label{L: "k"}}
	tg.Ptr().Set("a")
	tg.Ptr2().Set(tg.Val().L + "b")
	fmt.Println(tg.Size(), tg.v)

	pt := &Tagged[Num, *Num]{}
	pt.Ptr().Set("four")
	fmt.Println(pt.v, *pt.Ptr2())

	np := new(Tagged[Label, *Label])
	np.Ptr().Set("new")
	var zv Tagged[Num, *Num]
	fmt.Println(np.v, zv.Size(), zv.v)

	sl := []Tagged[Label, *Label]{{v: Label{L: "s0"}}, {}}
	sl[1].Ptr().Set("s1")
	mp := map[string]Tagged[Num, *Num]{"m": {v: 7}}
	arr := [2]Tagged[Num, *Num]{{v: 1}, {v: 2}}
	fmt.Println(sl[0].v, sl[1].v, mp["m"].v, arr[1].Val(), len(arr))

	tr := Tri[Label, *Label, int]{v: Label{L: "t"}, u: 9}
	tr.Ptr().Set("tri")
	fmt.Println(tr.v, tr.Other())

	pl := Plain[Num, *Num]{v: 3}
	pl.Ptr().Set("plain")
	fmt.Println(pl.v)

	h := holder{t: Tagged[Label, *Label]{v: Label{L: "h"}}, ts: []Tagged[Num, *Num]{{v: 5}}}
	h.t.Ptr().Set("held")
	w := wrap{Tagged[Label, *Label]{v: Label{L: "w"}}}
	w.Ptr().Set("wrapped")
	fmt.Println(h.t.v, h.ts[0].v, w.v, w.Size(), pass(h.t).v)

	var al TL = TL{v: Label{L: "alias"}}
	conv := Tagged[Label, *Label](al)
	b := build[Label, *Label](Label{L: "built"})
	b.Ptr().Set(b.v.L + "!")
	fmt.Println(al.v, conv.v, b.v, build[Num](4).v)

	var anyv any = tg
	_, ok := anyv.(Tagged[Label, *Label])
	fmt.Printf("%v %T\n", ok, anyv)
}
