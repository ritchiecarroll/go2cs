// Each value must be the one type its plain name gives.
package main

import (
	"fmt"

	"wa6/lib"
)

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }

type own[S lib.Labeler] = lib.Holder[S]

func mainLocal[S lib.Both](x S) any {
	type local = lib.Holder[S]
	type viaOwn = own[S]
	return []any{&local{Items: []S{x}}, &viaOwn{Items: []S{x}}}
}

func mainArg[S lib.Both](x S) any { return lib.Wrap[own[S]]{V: own[S]{Items: []S{x}}} }
func mainPair[S lib.Both](x S) any {
	return lib.Pair[*own[S], S]{First: &own[S]{Items: []S{x}}, Second: x}
}
func mainH[S lib.Both](x S) any { return &lib.Holder[*own[S]]{Items: []*own[S]{{Items: []S{x}}}} }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	a := lib.Local(tag("a"))
	b := lib.Local2(tag("b"))
	c := lib.LocalSl(tag("c"))
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[lib.Holder[tag]](b), is[[]*lib.Holder[tag]](c), a.(*lib.Holder[tag]).Text(), len(b.(lib.Holder[tag]).Items), fmt.Sprintf("%T %T %T", a, b, c))
}

func u0002() string {
	ok, t := lib.LocalAssert[tag](&lib.Holder[tag]{Items: []tag{"x"}})
	ok2, _ := lib.LocalAssert[tag](lib.Local(tag("y")))
	ok3, _ := lib.LocalAssert[tag](&lib.Holder[*lib.Holder[tag]]{})
	return fmt.Sprint(ok, t, ok2, ok3, lib.LocalSwitch[tag](lib.Local(tag("z"))), lib.LocalSwitch[tag](lib.LocalSl(tag("z"))), lib.LocalSwitch[tag](&lib.Holder[tag]{}), lib.LocalSwitch[tag](1))
}

func u0003() string {
	w := lib.ArgW(tag("w"))
	p := lib.ArgP(tag("p"))
	l := lib.ArgL(tag("l"))
	_, ok := w.(lib.Wrap[lib.Holder[tag]])
	return fmt.Sprint(ok, is[*lib.Wrap[*lib.Holder[tag]]](p), is[lib.List[lib.Holder[tag]]](l), is[lib.Wrap[lib.Alias[tag]]](w), p.(*lib.Wrap[*lib.Holder[tag]]).V.Text(), fmt.Sprintf("%T %T %T", w, p, l))
}

func u0004() string {
	h := lib.ArgH(tag("h"))
	pr := lib.ArgPair(tag("q"))
	_, ok := h.(*lib.Holder[*lib.Holder[tag]])
	_, okP := pr.(lib.Pair[*lib.Holder[tag], tag])
	return fmt.Sprint(ok, okP, is[*lib.Holder[*lib.Alias[tag]]](h), h.(*lib.Holder[*lib.Holder[tag]]).Text(), pr, fmt.Sprintf("%T", pr))
}

func u0005() string {
	w, p := lib.ArgTyped(tag("t"))
	var w2 lib.Wrap[*lib.Holder[tag]] = w
	var p2 lib.Pair[tag, *lib.Holder[tag]] = p
	a1, b1, c1 := lib.ArgAssert[tag](lib.ArgW(tag("a")))
	a2, b2, c2 := lib.ArgAssert[tag](lib.ArgH(tag("a")))
	a3, b3, c3 := lib.ArgAssert[tag](lib.ArgPair(tag("a")))
	return fmt.Sprint(w2.V.Text(), p2, a1, b1, c1, a2, b2, c2, a3, b3, c3)
}

func u0006() string {
	ml := mainLocal(tag("m")).([]any)
	a := mainArg(tag("a"))
	p := mainPair(tag("p"))
	h := mainH(tag("h"))
	return fmt.Sprint(is[*lib.Holder[tag]](ml[0]), is[*lib.Holder[tag]](ml[1]), is[lib.Wrap[lib.Holder[tag]]](a), is[lib.Pair[*lib.Holder[tag], tag]](p), is[*lib.Holder[*lib.Holder[tag]]](h), p, h.(*lib.Holder[*lib.Holder[tag]]).Text())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
}
