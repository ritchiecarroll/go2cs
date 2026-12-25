package main

import (
	"errors"
	"fmt"

	"example.com/x78b/lib"
)

type tag string

func (t tag) Label() string { return "<" + string(t) + ">" }
func (t tag) Size() int     { return len(t) }
func (t tag) Name() string  { return "tag" }

type obj struct{ n int }

func (o *obj) Label() string { return fmt.Sprint("obj", o.n) }
func (o *obj) Size() int     { return o.n }
func (o *obj) Name() string  { return "obj" }

type val struct {
	obj2
	k int
}
type obj2 struct{ s string }

func (o obj2) Label() string { return o.s }
func (o obj2) Size() int     { return len(o.s) }
func (o obj2) Name() string  { return "obj2" }

type cfg struct{ s string }

func (c *cfg) Set(s string) { c.s = s }
func (c *cfg) Get() string  { return c.s }

type labeler interface{ Label() string }
type sized interface {
	labeler
	Size() int
}
type holder[S labeler] struct{ s S }
type tree[S labeler] struct {
	kids []tree[S]
	h    holder[S]
	m    map[string]*holder[S]
	f    func(S) holder[S]
}
type alias[S sized] = holder[S]
type aliasT[S sized] = tree[S]
type libAlias[S lib.Both] = lib.Holder[S]
type err[S labeler] struct{ s S }

func (e *err[S]) Error() string { return "err " + e.s.Label() }

func mk[S sized](s S) holder[S]  { return holder[S]{s} }
func mkA[S sized](s S) alias[S]  { return alias[S]{s} }
func mkAny[S sized](s S) any     { return holder[S]{s} }
func mkErr[S sized](s S) error   { return &err[S]{s} }
func mkTree[S sized](s S) *tree[S] {
	t := &tree[S]{h: mk(s), m: map[string]*holder[S]{}, f: mk[S]}
	h := t.f(s)
	t.m["a"] = &h
	t.kids = append(t.kids, tree[S]{h: h}, *new(tree[S]))
	return t
}
func isH[S sized](v any) bool  { _, ok := v.(holder[S]); return ok }
func isA[S sized](v any) bool  { _, ok := v.(alias[S]); return ok }
func libHold[S lib.Wide](s S) *lib.Holder[S]   { return lib.HoldBoth(s) }
func libAl[S lib.Wide](s S) libAlias[S]        { return libAlias[S]{Items: []S{s, s}} }
func libIs[S interface {
	Size() int
	Label() string
}](v any) (a, b bool) {
	_, a = v.(lib.Holder[S])
	_, b = v.(*lib.Holder[S])
	return
}
func chans[S sized](s S) string {
	c := make(chan holder[S], 1)
	c <- mk(s)
	return (<-c).s.Label()
}

func run[S lib.Wide](name string, s S) {
	fmt.Println("==", name)
	h := mk(s)
	_, a1 := any(h).(holder[S])
	fmt.Println(a1, isH[S](h), isA[S](h), isH[S](mkAny(s)), isA[S](mkA(s)), isH[S](mkA(s)), isH[S](3), h.s.Label())
	t := mkTree(s)
	fmt.Println(len(t.kids), t.kids[0].h.s.Label(), t.m["a"].s.Label(), t.f(s).s.Label(), isH[S](t.h), isH[S](*t.m["a"]))
	var e *err[S]
	fmt.Println(errors.As(fmt.Errorf("w: %w", mkErr(s)), &e), e)
	fmt.Println(chans(s))
	for _, v := range []any{lib.AnyBoth(s), lib.AnyPtr(s), lib.MkPair(s), lib.MkPairA(s), lib.MkList(s, s), lib.MkMap(s, s, s), lib.HoldAlias(s), lib.HoldWide(s), lib.HoldInline(s), lib.Hold(s), libHold(s), libAl(s), []lib.Holder[S]{{}}, lib.SliceA[S]{{}, {}}, lib.PtrA[S](lib.Hold(s)), h} {
		a, b := libIs[S](v)
		fmt.Println(lib.Kind[S](v), lib.IsHolder[S](v), a, b)
	}
	fmt.Println(lib.Hold(s).Add(s).Add(s).Copy().Items[2].Size(), lib.HoldBoth(s).Add(s).First())
}

func main() {
	run("tag", tag("abc"))
	run("obj", &obj{7})
	run("val", val{obj2{"vv"}, 2})
	run("pval", &val{obj2{"pp"}, 2})
	run[lib.Wide]("iface", tag("dyn"))

	_, x1 := lib.AnyBoth(tag("q")).(lib.Holder[tag])
	_, x2 := lib.AnyPtr(&obj{1}).(*lib.Holder[*obj])
	_, x3 := mkAny(tag("z")).(holder[tag])
	_, x4 := mkAny(tag("z")).(alias[tag])
	_, x5 := any(lib.HoldAlias(tag("z"))).(lib.HA[tag])
	fmt.Println(x1, x2, x3, x4, x5)
	var p *lib.Holder[tag] = lib.HoldWide(tag("k"))
	var q lib.Pair[tag, tag] = lib.MkPairA(tag("k"))
	var l lib.List[*obj] = lib.MkList(&obj{4}, &obj{5})
	var m lib.Map[int, tag] = lib.MkMap(tag("m"))
	fmt.Println(p.First(), q, l.Sum(), m[0].Label(), p.Copy())
	b, s := lib.NewBox[cfg]("in")
	b.Fill("again")
	fmt.Println(b.V.s, s)
	fmt.Println(any(b) != nil, lib.Holder[tag]{}.Items == nil)
}
