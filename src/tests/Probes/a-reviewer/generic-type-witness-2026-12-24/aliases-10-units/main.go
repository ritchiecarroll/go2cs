// Each value built through an alias must be the one type its plain name gives.
package main

import (
	"fmt"

	"wa1/lib"
	"wa1/mid"
)

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }
func (t tag) Name() string  { return "tag" }

type mine[S lib.Labeler] = lib.Holder[S]
type mineTag = lib.Alias[tag]
type minePair[S lib.Labeler] = lib.Pair[tag, S]

func via[S lib.Both](x S) any  { return &mine[S]{Items: []S{x}} }
func viaP[S lib.Both](x S) any { return minePair[S]{"m", x} }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	a := lib.ViaAlias(tag("a"))
	v := lib.ViaAliasV(tag("v"))
	_, ok := a.(*lib.Holder[tag])
	_, okA := a.(*lib.Alias[tag])
	return fmt.Sprint(ok, okA, is[lib.Holder[tag]](v), is[lib.Alias2[tag]](v), fmt.Sprintf("%T %T", a, v), a.(*lib.Holder[tag]).Text())
}

func u0002() string {
	var h *lib.Holder[tag] = lib.ViaAlias2(tag("b"))
	var p lib.PAlias[tag] = lib.ViaP(tag("p"))
	var q *lib.Holder[tag] = p
	var x any = lib.ViaAlias2(tag("c"))
	return fmt.Sprint(h.Text(), p.Text(), q.Text(), is[*lib.Holder[tag]](x), is[lib.PAlias[tag]](x), is[*lib.Holder[tag]](any(p)))
}

func u0003() string {
	s := lib.ViaS(tag("s"))
	m := lib.ViaM(tag("m"))
	_, ok := s.([]lib.Holder[tag])
	_, okM := m.(map[string]*lib.Holder[tag])
	return fmt.Sprint(ok, okM, is[lib.SAlias[tag]](s), is[lib.MAlias[tag]](m), fmt.Sprintf("%T %T", s, m), m.(map[string]*lib.Holder[tag])["k"].Text())
}

func u0004() string {
	t := lib.ViaTagged(tag("x"))
	w := lib.ViaSwapped(tag("y"))
	tw := lib.ViaTwice(tag("z"))
	_, ok := t.(lib.Pair[tag, lib.Tag])
	_, okW := w.(lib.Pair[lib.Tag, tag])
	_, no := w.(lib.Pair[tag, lib.Tag])
	var pp lib.Pair[tag, tag] = tw
	return fmt.Sprint(ok, okW, no, is[lib.Tagged[tag]](t), is[lib.Swapped[tag, lib.Tag]](w), is[lib.Twice[tag]](any(tw)), t, w, pp, fmt.Sprintf("%T %T", t, w))
}

func u0005() string {
	b := lib.ViaB(tag("b"))
	l := lib.LabOnly(tag("l"))
	ta := lib.ViaTagAlias("ta")
	return fmt.Sprint(is[*lib.Holder[tag]](b), is[*lib.BAlias[tag]](b), is[*lib.Holder[tag]](l), is[*lib.Holder[lib.Tag]](ta), is[*lib.TagAlias](ta), is[*lib.Holder[tag]](ta))
}

func u0006() string {
	a, p, m := lib.Typed(tag("t"))
	var x, y, z any = a, p, m
	return fmt.Sprint(is[lib.Holder[tag]](x), is[*lib.Holder[tag]](y), is[map[string]*lib.Holder[tag]](z), p.Text(), m["p"].Text(), len(a.Items))
}

func u0007() string {
	a1, b1, c1 := lib.IsAlias[tag](lib.ViaAlias(tag("a")))
	a2, b2, c2 := lib.IsAlias[tag](lib.ViaTagged(tag("a")))
	a3, b3, c3 := lib.IsAlias[tag](lib.ViaS(tag("a")))
	a4, b4, c4 := lib.IsAlias[tag](&lib.Holder[tag]{})
	a5, _, _ := lib.IsAlias[lib.Tag](lib.ViaAlias(tag("a")))
	return fmt.Sprint(a1, b1, c1, a2, b2, c2, a3, b3, c3, a4, b4, c4, a5)
}

func u0008() string {
	return fmt.Sprint(lib.Kind[tag](lib.ViaAlias(tag("a"))), lib.Kind[tag](lib.ViaSwapped(tag("a"))), lib.Kind[tag](lib.ViaTagged(tag("a"))), lib.Kind[tag](lib.ViaM(tag("a"))), lib.Kind[tag](&lib.Holder[tag]{}), lib.Kind[tag](lib.Pair[tag, lib.Tag]{}), lib.Kind[tag](lib.ViaS(tag("a"))))
}

func u0009() string {
	a := mid.Via(tag("a"))
	b := mid.Via2(tag("b"))
	t := mid.ViaT(tag("t"))
	l := mid.ViaL(tag("l"))
	mb := mid.ViaMB(tag("mb"))
	sl := mid.ViaSl(tag("sl"))
	th := mid.Thru(tag("th"))
	var h *lib.Holder[tag] = mb
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), is[lib.Pair[tag, lib.Tag]](t), is[*lib.Holder[tag]](l), h.Text(), is[[]*lib.Holder[tag]](sl), is[*lib.Holder[tag]](th), is[*mid.MAl[tag]](a), is[mid.MTag[tag]](t), fmt.Sprintf("%T", sl))
}

func u0010() string {
	a := via(tag("a"))
	p := viaP(lib.Tag("p"))
	var mt mineTag
	mt.Items = append(mt.Items, "x")
	var x any = &mt
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*mine[tag]](a), is[lib.Pair[tag, lib.Tag]](p), is[minePair[lib.Tag]](p), is[*lib.Holder[tag]](x), mt.Text(), p)
}

func main() {
	for i, f := range []func() string{u0001, u0002, u0003, u0004, u0005, u0006, u0007, u0008, u0009, u0010} {
		show(i+1, f)
	}
}
