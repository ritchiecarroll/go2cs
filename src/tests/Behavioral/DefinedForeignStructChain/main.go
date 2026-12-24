// Go converts between two struct types whose fields are the same, however many definitions lie between a type and the
// struct it comes down to, and whichever packages declare them. A C# operator has to be declared in one of its two
// types, and a type over another package's struct has no fields of its own to build from.
package main

import (
	"fmt"

	"DefinedForeignStructChain/dom"
)

type own dom.PostUser
type ownDeep own

type plain struct {
	Name string
	Tags []string
}

type ownBox dom.Box

func (b ownBox) get() int { return dom.Box(b).Get() }

type ownNest dom.NestOver

type ownInt dom.GenInt
type ownInts ownInt
type ownStr dom.Gen[string]
type ownGen[T any] dom.Gen[T]
type ownPair[T any] dom.Pair[T]
type box[T any] struct{ V T }
type ownDuo dom.DuoInt
type duo[K, V any] struct {
	Key  K
	Vals []V
}

func main() {
	foreign()
	local()
	unnamed()
	pointers()
	copies()
	hidden()
	generics()
}

// Both types are another package's.
func foreign() {
	u := dom.User{Name: "a", Tags: []string{"x"}}
	b, p, d := dom.Body(u), dom.PostUser(u), dom.Deep(u)
	o, ob := dom.Other(b), dom.OtherBody(p)
	fmt.Println(b, p, d, o, ob)
	fmt.Println(dom.User(p), dom.User(d), dom.Body(d), dom.PostUser(ob), dom.Other(d), dom.User(ob), dom.User(d).Hello())

	t, tb := dom.Twin(u), dom.TwinBody(u)
	fmt.Println(t, tb, dom.User(tb), dom.Deep(tb), dom.Alias(tb), dom.PostUser(t))
	fmt.Printf("%T %T %T\n", d, tb, dom.Alias(tb))
}

// One type is this package's.
func local() {
	u := dom.User{Name: "b", Tags: []string{"y"}}
	d := dom.Deep(u)
	fmt.Println(own(u), ownDeep(u), ownDeep(d), ownDeep(dom.PostUser(u)), dom.User(ownDeep(d)), dom.Deep(own(u)))
	fmt.Println(plain(d), dom.Deep(plain(u)), dom.TwinBody(own(u)), own(plain(u)), plain(ownDeep(u)))
}

func unnamed() {
	lit := struct {
		Name string
		Tags []string
	}{"lit", nil}
	fmt.Println(dom.Deep(lit), dom.PostUser(lit), dom.OtherBody(lit), own(dom.PostUser(lit)))

	var d dom.Deep = lit
	d.Name = "back"
	lit = d
	fmt.Println(d, lit)
}

func pointers() {
	u := dom.User{Name: "c"}
	rename := func(p *dom.PostUser) { p.Name += "!" }
	rename((*dom.PostUser)(&u))

	twin := (*dom.TwinBody)(&u)
	twin.Name += "?"
	fmt.Println(u.Name, twin.Name, (*own)(&u).Name)
}

func copies() {
	g := dom.Grid{Cells: [2]int{1, 2}}
	over := dom.GridOver2(g)
	back := dom.Grid(over)
	over.Cells[0] = 9
	back.Cells[1] = 8
	fmt.Println(g, over, back)

	n := dom.Nest{}
	n.In.A, n.In.B = 3, 4
	n2 := dom.NestOver2(n)
	n2.In.A = 5
	fmt.Println(n, n2, dom.Nest(n2), ownNest(n2), dom.NestOver2(ownNest(n)))
}

// A field no other package can name goes with the rest.
func hidden() {
	b := dom.Box{Text: "t"}.Set(4)
	fmt.Println(dom.BoxOver(b), dom.BoxOver(dom.BoxOver2(b)), dom.Box(dom.BoxOver2(b)).Get())
	fmt.Println(ownBox(dom.BoxOver(b)).get(), dom.BoxOver(ownBox(b)), ownBox(dom.BoxOver2(b)).Text)
}

func generics() {
	g := dom.GenInt{V: 6}
	fmt.Println(dom.GenInts(g), dom.Gen[int](dom.GenInts(g)), dom.GenInts(dom.Gen[int]{V: 7}), dom.GenInts(dom.Rival[int]{V: 8}))
	fmt.Println(ownInt(g), dom.Gen[int](ownInt(g)), dom.GenInts(ownInt(g)), ownInts(g), dom.Gen[int](ownInts(g)))
	fmt.Println(ownInts(dom.Gen[int]{V: 9}), ownInt(dom.GenInts(g)), ownInt(box[int]{V: 1}), box[int](ownInts(g)))
	fmt.Println(dom.GenInts(box[int]{V: 2}), ownInt(dom.Rival[int]{V: 3}), dom.Rival[int](ownInts(g)))
	s := ownStr(dom.Gen[string]{V: "s"})
	fmt.Println(s, ownGen[string](s), dom.Gen[string](ownGen[string](s)), ownPair[int](dom.Gen[int](g)), dom.Gen[int](ownPair[int]{V: 4}))

	o := ownDuo(duo[string, int]{Key: "k", Vals: []int{1, 2}})
	l, f := duo[string, int](o), dom.Duo[string, int](o)
	l.Key, l.Vals[0] = "l", 5
	fmt.Println(o, l, f, dom.DuoInt(l), dom.DuoInts(f), dom.DuoInts(o), ownDuo(dom.DuoInts(l)))
}
