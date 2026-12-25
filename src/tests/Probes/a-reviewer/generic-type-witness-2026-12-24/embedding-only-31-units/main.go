// Every place that names a generic type of another package by its type argument: does each name the same type?
package main

import (
	"fmt"
	"reflect"

	"wf1/lib"
	"wf1/mid"
)

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }
func (t tag) Name() string  { return "tag" }

type ptag struct{ s string }

func (p *ptag) Label() string { return p.s }
func (p *ptag) Size() int     { return len(p.s) }
func (p *ptag) Name() string  { return "ptag" }

type local interface {
	lib.Both
	Name() string
}

func mine[S lib.Both](s S) *lib.Holder[S]               { return lib.Hold(s, s) }
func mine2[S mid.More](s S) *lib.Holder[S]              { return mid.Through2(s) }
func mine3[S local](s S) (*lib.Holder[S], lib.Sized[S]) { return mine(s), lib.Size1(s) }
func mine4[S lib.Labeler](s S) *lib.Holder[S]           { return lib.Same(s) }

type own[S lib.Both] struct{ h *lib.Holder[S] }

func newOwn[S lib.Both](s S) own[S] { return own[S]{lib.Hold(s)} }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func show(id int, f func() string) { fmt.Printf("%04d %s\n", id, f()) }

func u0001() string {
	h := lib.Hold(tag("a"), tag("bb"))
	var x any = h
	_, ok := x.(*lib.Holder[tag])
	return fmt.Sprint(ok, h.Text(), fmt.Sprintf("%T", h))
}

func u0002() string {
	var h *lib.Holder[tag] = lib.Hold(tag("c"))
	return fmt.Sprint(h.Text(), lib.Show(h), h.Len())
}

func u0003() string {
	var x any = lib.Hold(tag("a"))
	switch v := x.(type) {
	case *lib.Holder[lib.Tag]:
		return "lib.Tag " + v.Text()
	case *lib.Holder[tag]:
		return "tag " + v.Text()
	}
	return "none"
}

func u0004() string {
	a := lib.Hold[tag]("a", "b")
	b := lib.Same[tag]("c")
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), reflect.TypeOf(a) == reflect.TypeOf(b), a.Text(), b.Text())
}

func u0005() string {
	var a any = lib.Hold(tag("a"))
	var b any = lib.Same(tag("a"))
	var c any = &lib.Holder[tag]{}
	return fmt.Sprint(fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b), reflect.TypeOf(a) == reflect.TypeOf(c), reflect.TypeOf(b) == reflect.TypeOf(c))
}

func u0006() string {
	z := lib.Size1(tag("abc"))
	var x any = z
	_, ok := x.(lib.Sized[tag])
	var y lib.Sized[tag] = lib.SizeOnly(tag("ab"))
	return fmt.Sprint(ok, z.Total(), y.Total(), reflect.TypeOf(z) == reflect.TypeOf(y))
}

func u0007() string {
	p := lib.MakePair(tag("a"), tag("bb"))
	q := lib.MakePair[tag](tag("c"), lib.Tag("ddd"))
	var x any = p
	_, ok := x.(lib.Pair[tag, tag])
	return fmt.Sprint(ok, is[lib.Pair[tag, lib.Tag]](q), p.String(), q.String(), is[fmt.Stringer](p))
}

func u0008() string {
	h := lib.Deep(tag("a"), tag(""), tag("cc"))
	return fmt.Sprint(is[*lib.Holder[tag]](h), h.Text())
}

func u0010() string {
	a := lib.Rec1(3, tag("a"), tag(""))
	b := lib.Rec2(2, tag("b"), tag(""))
	c := lib.Rec1(0, tag("c"))
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), is[*lib.Holder[tag]](c), a.Len(), b.Len(), c.Len())
}

func u0011() string {
	h := lib.Hold(tag("a"), tag("bb"))
	m := lib.Map(h, func(t tag) lib.Tag { return lib.Tag(t + "!") })
	n := lib.Map(m, func(t lib.Tag) tag { return tag(t + "?") })
	return fmt.Sprint(is[*lib.Holder[lib.Tag]](m), is[*lib.Holder[tag]](n), m.Text(), n.Text())
}

func u0012() string {
	a := lib.NewAlias("p", "qq")
	b := lib.Explicit()
	var c *lib.Alias = lib.Hold(lib.Tag("r"))
	var d *lib.GAlias[tag] = lib.NewG(tag("s"))
	return fmt.Sprint(is[*lib.Holder[lib.Tag]](a), is[*lib.Alias](b), is[*lib.Holder[lib.Tag]](c), is[*lib.Holder[tag]](d), a.Text(), b.Text(), c.Text(), d.Text())
}

func u0013() string {
	w := lib.NewWrap(tag("a"), tag("bb"))
	var x any = w
	_, ok := x.(lib.Wrap[tag])
	return fmt.Sprint(ok, is[*lib.Holder[tag]](w.Holder), w.Text(), w.Extra, is[lib.Texter](w))
}

func u0014() string {
	a := mid.Through(tag("a"))
	b := mid.Through2(tag("b"))
	c := mid.SameT(tag("c"))
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), is[*lib.Holder[tag]](c), a.Text(), b.Text(), c.Text())
}

func u0015() string {
	b := mid.NewBox(tag("abc"))
	var x any = b
	_, ok := x.(mid.Box[tag])
	return fmt.Sprint(ok, is[*lib.Holder[tag]](b.H), is[lib.Sized[tag]](b.Z), b.Both(), b.Z.Total())
}

func u0016() string {
	e := mid.NewEmb(tag("a"), tag("bb"))
	var t mid.TagBox
	t.Items = append(t.Items, "x")
	p := mid.Pairs(tag("a"), tag("bb"))
	return fmt.Sprint(is[mid.Emb[tag]](e), is[*lib.Holder[tag]](e.Holder), e.Text(), t.Len(), is[lib.Holder[lib.Tag]](t.Holder), is[lib.Pair[tag, tag]](p), p.String())
}

func u0017() string {
	h := lib.Hold(tag("a"))
	f := (*lib.Holder[tag]).Text
	g := lib.Hold[tag]
	var fn func(...tag) *lib.Holder[tag] = lib.Hold[tag]
	l := lib.Holder[tag].Len
	return fmt.Sprint(f(h), is[*lib.Holder[tag]](g("z")), fn(tag("y"), tag("")).Text(), l(*h))
}

func u0018() string {
	a := mine(tag("a"))
	b := mine2(tag("b"))
	c, z := mine3(tag("cc"))
	d := mine4(tag("d"))
	o := newOwn(tag("e"))
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), is[*lib.Holder[tag]](c), is[lib.Sized[tag]](z), is[*lib.Holder[tag]](d), is[own[tag]](o), is[*lib.Holder[tag]](o.h), a.Text(), z.Total())
}

func u0019() string {
	p := lib.Hold(&ptag{"p"}, &ptag{""})
	i := lib.Hold[lib.Both](tag("a"), lib.Tag("b"))
	l := lib.Same[lib.Labeler](tag("c"), &ptag{"d"})
	return fmt.Sprint(is[*lib.Holder[*ptag]](p), is[*lib.Holder[lib.Both]](i), is[*lib.Holder[lib.Labeler]](l), is[*lib.Holder[lib.Both]](l), p.Text(), i.Text(), l.Text())
}

func u0020() string {
	m := map[string]*lib.Holder[tag]{"k": lib.Hold(tag("a"))}
	c := make(chan *lib.Holder[tag], 1)
	c <- mid.Through(tag("b"))
	s := []any{lib.Hold(tag("c")), m["k"], <-c}
	n := 0
	for _, v := range s {
		if _, ok := v.(*lib.Holder[tag]); ok {
			n++
		}
	}
	var t lib.Texter = lib.Hold(tag("d"))
	_, ok := t.(*lib.Holder[tag])
	return fmt.Sprint(n, ok, t.Text())
}

func u0021() string {
	f := func() *lib.Holder[tag] { return lib.Hold(tag("a")) }
	c := make(chan any, 1)
	go func() { c <- lib.Rec1(1, tag("b")) }()
	v := <-c
	st := struct {
		h *lib.Holder[tag]
		z lib.Sized[tag]
	}{lib.Hold(tag("c")), lib.Size1(tag("dd"))}
	return fmt.Sprint(is[*lib.Holder[tag]](f()), is[*lib.Holder[tag]](v), st.h.Text(), st.z.Total())
}

func u0022() string {
	h := *lib.Hold(tag("a"), tag("b"))
	var x any = h
	_, ok := x.(lib.Holder[tag])
	return fmt.Sprint(ok, h.Len(), fmt.Sprintf("%T", x))
}

func u0024() string {
	a := lib.Hold(tag("a"))
	b := lib.Hold(lib.Tag("a"))
	var x, y any = a, b
	return fmt.Sprint(x == y, reflect.TypeOf(x) == reflect.TypeOf(y), is[*lib.Holder[lib.Tag]](x), is[*lib.Holder[tag]](y), x == any(a))
}

func u0025() string {
	hs := []*lib.Holder[tag]{lib.Hold(tag("a")), lib.Same(tag("b")), mid.Through2(tag("c")), mine(tag("d")), lib.Deep(tag("e")), lib.Rec2(1, tag("g"))}
	s := ""
	for _, h := range hs {
		s += lib.Show(h) + " "
	}
	return s
}

func u0027() string {
	s := lib.Strong[tag]{V: "st"}
	w := s.Weak()
	z := s.Z()
	h, z2 := (&s).Both()
	var m lib.Maker[tag] = s
	return fmt.Sprint(is[*lib.Holder[tag]](w), is[lib.Sized[tag]](z), is[*lib.Holder[tag]](h), is[lib.Sized[tag]](z2), lib.Use[tag](s), lib.Use(m), is[lib.Maker[tag]](s), h.Text(), z2.Total())
}

func u0028() string {
	mk := lib.MakerOf[tag]()
	h := mk("a", "bb")
	n := lib.Each([]*lib.Holder[tag]{h, lib.Hold(tag("c")), lib.Same(tag("d"))}, func(h *lib.Holder[tag]) int { return h.Len() })
	f := (*lib.Holder[tag]).Len
	_ = f
	return fmt.Sprint(is[*lib.Holder[tag]](h), n, is[func(...tag) *lib.Holder[tag]](mk))
}

func u0029() string {
	m, z, c := lib.Group(tag("a"), tag("bb"), tag("c"))
	var mm map[int]*lib.Holder[tag] = m
	var zz []lib.Sized[tag] = z
	first := <-c
	return fmt.Sprint(len(mm), mm[1].Text(), mm[2].Text(), len(zz), zz[1].Total(), is[*lib.Holder[tag]](first), is[map[int]*lib.Holder[tag]](m), is[[]lib.Sized[tag]](z), is[chan *lib.Holder[tag]](c))
}

func u0030() string {
	p, hb, ha := lib.Cross(tag("a"), lib.Tag("b"))
	q, hp, _ := lib.Cross[tag, *ptag]("c", &ptag{"d"})
	return fmt.Sprint(is[lib.Pair[tag, tag]](p), is[*lib.Holder[lib.Tag]](hb), is[*lib.Holder[tag]](ha), is[*lib.Holder[*ptag]](hp), p.String(), q.String(), hb.Text(), hp.Text())
}

func u0031() string {
	a := lib.AsAny(tag("a"))
	t := lib.AsTexter(tag("b"))
	_, ok := t.(*lib.Holder[tag])
	return fmt.Sprint(is[*lib.Holder[tag]](a), ok, lib.Is[tag](a), lib.Is[lib.Tag](a), lib.Is[tag](lib.Same(tag("c"))), lib.Is[tag](&lib.Holder[tag]{}), lib.Is[tag](mid.Through2(tag("d"))))
}

func u0032() string {
	return fmt.Sprint(lib.Kind[tag](lib.Hold(tag("a"))), lib.Kind[tag](lib.Size1(tag("a"))), lib.Kind[tag](lib.SizeOnly(tag("a"))), lib.Kind[tag](lib.MakePair(tag("a"), tag("b"))), lib.Kind[tag](lib.Hold(lib.Tag("a"))), lib.Kind[lib.Tag](lib.NewAlias("x")), lib.Kind[tag](lib.Sized[tag]{}), lib.Kind[tag](lib.Pair[tag, tag]{}))
}

func call[S lib.Both](f func(...S) *lib.Holder[S], s S) *lib.Holder[S] { return f(s, s) }

func mine5[S lib.Both](s S) any {
	f := lib.Hold[S]
	g := lib.Same[S]
	return []any{f(s), g(s)}
}

func (o own[S]) get() *lib.Holder[S] { return lib.Same(o.h.Items...) }

func u0037() string {
	var fn func(...tag) *lib.Holder[tag] = lib.Hold
	a := call(lib.Hold, tag("a"))
	b := call(lib.Same[tag], tag("b"))
	c := call(fn, tag("c"))
	m := mine5(tag("d")).([]any)
	o := newOwn(tag("e"))
	return fmt.Sprint(is[*lib.Holder[tag]](a), is[*lib.Holder[tag]](b), is[*lib.Holder[tag]](c), is[*lib.Holder[tag]](m[0]), is[*lib.Holder[tag]](m[1]), is[*lib.Holder[tag]](o.get()), a.Text(), b.Text(), c.Text(), o.get().Text())
}

func u0038() string {
	n := lib.Chain(tag("a"), tag("b"), tag("c"))
	var x any = n
	_, ok := x.(*lib.Node[tag])
	all := n.All()
	p := lib.Chain[lib.Both](tag("d"), lib.Tag("e"))
	return fmt.Sprint(ok, is[*lib.Holder[tag]](n.H), is[*lib.Holder[tag]](all), is[*lib.Holder[tag]](n.Next.H), all.Text(), is[*lib.Node[lib.Both]](p), is[*lib.Holder[lib.Both]](p.All()), p.All().Text())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(24, u0024)
	show(25, u0025)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(37, u0037)
	show(38, u0038)
}
