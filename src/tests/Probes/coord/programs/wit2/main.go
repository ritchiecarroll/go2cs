package main

import (
	"fmt"

	"example.com/wit2/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("t", t.n) }
func (t tag) Size() int     { return t.n }

type ptag struct{ n int }

func (t *ptag) Label() string { return fmt.Sprint("p", t.n) }
func (t *ptag) Size() int     { return t.n }

type num int

func (n num) Label() string { return fmt.Sprint("n", int(n)) }
func (n num) Size() int     { return int(n) }

type own[S lib.Labeler] struct{ v S }

func newOwn[S lib.Both](v S) *own[S] { return &own[S]{v} }

func (o *own[S]) hold() *lib.Holder[S] { return lib.Same(o.v) }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func main() {
	h := lib.Hold(tag{1}, tag{0}, tag{3})
	var hv *lib.Holder[tag] = lib.Hold(tag{4})
	hv = lib.Through(tag{5})
	fmt.Println(h.Text(), hv.Text(), is[*lib.Holder[tag]](h), is[*lib.Holder[tag]](hv))
	fmt.Println(is[lib.Sized[tag]](lib.AsAny(tag{2})), is[lib.Sized[num]](lib.AsAny(num(2))), is[lib.Sized[num]](lib.AsAny(tag{2})))
	p := lib.MakePair(num(7))
	var pv lib.Pair[num] = p
	var z lib.Sized[num] = p.Z
	z = pv.Sized()
	hn := p.Holder()
	hn = lib.Hold(num(8))
	p.H = hn
	fmt.Println(z.Total(), hn.Text(), is[*lib.Holder[num]](p.H), is[lib.Pair[num]](p), p.H.Text())
	fmt.Println(lib.Take(h), lib.TakeBoth(h, lib.Sized[tag]{V: tag{1}, N: 1}), lib.Each(h, func(t tag) bool { return t.n > 1 }))
	m := lib.Table(tag{6})
	m["x"] = lib.Same(tag{9})
	m["y"] = &lib.Holder[tag]{}
	fmt.Println(len(m), m["t6"].Text(), m["x"].Text(), is[map[string]*lib.Holder[tag]](m))
	c := lib.Chan(num(3))
	c <- lib.Sized[num]{V: 4, N: 4}
	fmt.Println((<-c).Total(), is[chan lib.Sized[num]](c))
	fmt.Println(is[*lib.Holder[tag]](lib.Inline(tag{1})), is[*lib.Holder[tag]](lib.Factory[tag]()(tag{2})))
	f := lib.Hold[tag]
	var g func(...tag) *lib.Holder[tag] = lib.Hold[tag]
	fmt.Println(f(tag{1}).Text(), g(tag{2}).Text(), is[func(...tag) *lib.Holder[tag]](f))
	var i lib.Is[tag] = lib.AsIface(tag{3})
	fmt.Println(i.Text(), is[*lib.Holder[tag]](i))
	pp := lib.Hold(&ptag{1}, &ptag{2})
	var ppv *lib.Holder[*ptag] = pp
	fmt.Println(ppv.Text(), is[*lib.Holder[*ptag]](pp))
	bb := lib.Hold[lib.Both](tag{1}, &ptag{2}, num(3))
	var bbv *lib.Holder[lib.Both] = bb
	fmt.Println(bbv.Text(), is[*lib.Holder[lib.Both]](bb))
	o := newOwn(tag{4})
	var ov *own[tag] = o
	fmt.Println(ov.hold().Text(), is[*own[tag]](o), is[*lib.Holder[tag]](o.hold()))
	switch v := any(lib.Hold(num(1))).(type) {
	case *lib.Holder[tag]:
		fmt.Println("tag", v.Text())
	case *lib.Holder[num]:
		fmt.Println("num", v.Text())
	default:
		fmt.Printf("default %T\n", v)
	}
}
