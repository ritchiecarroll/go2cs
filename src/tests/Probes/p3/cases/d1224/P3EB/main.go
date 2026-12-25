package main

import (
	"fmt"
	"math/rand"
	"unicode/utf8"

	"P3EB/depot"
	"P3EB/store"
)

type base interface {
	Get(k string) string
	Put(k, v string) int
	Limit() string
}

type mem map[string]string

func (m mem) Get(k string) string { return m[k] }
func (m mem) Put(k, v string) int { m[k] = v; return len(m) }
func (m mem) Limit() string       { return "mem" }

type impl struct {
	tag  string
	hits int
}

func (i impl) Get(k string) string  { return i.tag + ":" + k }
func (i *impl) Put(k, v string) int { i.hits++; return i.hits }
func (i impl) Limit() string        { return "impl " + i.tag }
func (i impl) Extra() string        { return "extra " + i.tag }

func use[B base](b B) string { return fmt.Sprint(b.Get("g"), "|", b.Put("p", "q"), "|", b.Limit()) }
func viaIface(b base) string { return fmt.Sprint(b.Get("i"), "|", b.Put("p", "q"), "|", b.Limit()) }

// tunicode: an embedded interface, overridden by a pointer and by a value receiver.
type tunicode struct {
	base
	n int
}

func (x *tunicode) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x tunicode) Limit() string        { return "0 over " + x.base.Limit() }

type outer_tunicode struct{ *tunicode }

func test_tunicode() {
	x := &tunicode{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_tunicode{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(0, s, x.n, len(x.base.(mem)))
}

// tcontainer: an embedded struct, a value method overridden by value and another by pointer.
type tcontainer struct {
	impl
	n int
}

func (x tcontainer) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tcontainer) Limit() string      { x.n++; return "1 limit" }

type outer_tcontainer struct{ tcontainer }

func test_tcontainer() {
	x := &tcontainer{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_tcontainer{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(1, s, x.n, x.hits, o.n, o.hits)
}

// tencoding: a pointer embed, two methods overridden by value.
type tencoding struct{ *impl }

func (x tencoding) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tencoding) Extra() string       { return "2 extra" }

func test_tencoding() {
	x := tencoding{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(2, s, x.hits)
}

// ttext: defined over a struct that promotes, one method of its own.
type src_ttext struct{ *impl }

func (s src_ttext) Get(k string) string { return "src " + s.impl.Get(k) }

type ttext src_ttext

func (x ttext) Limit() string { return "3 defined over " + x.impl.Limit() }

func test_ttext() {
	x := ttext{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_ttext(x).Get("a"), b.Limit())
	fmt.Println(3, s, x.hits)
}

// tsync: an embedded interface, overridden by a pointer and by a value receiver.
type tsync struct {
	base
	n int
}

func (x *tsync) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x tsync) Limit() string        { return "4 over " + x.base.Limit() }

type outer_tsync struct{ *tsync }

func test_tsync() {
	x := &tsync{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_tsync{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(4, s, x.n, len(x.base.(mem)))
}

// tmath: an embedded struct, a value method overridden by value and another by pointer.
type tmath struct {
	impl
	n int
}

func (x tmath) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tmath) Limit() string      { x.n++; return "5 limit" }

type outer_tmath struct{ tmath }

func test_tmath() {
	x := &tmath{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_tmath{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(5, s, x.n, x.hits, o.n, o.hits)
}

// tos: a pointer embed, two methods overridden by value.
type tos struct{ *impl }

func (x tos) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tos) Extra() string       { return "6 extra" }

func test_tos() {
	x := tos{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(6, s, x.hits)
}

// tio: defined over a struct that promotes, one method of its own.
type src_tio struct{ *impl }

func (s src_tio) Get(k string) string { return "src " + s.impl.Get(k) }

type tio src_tio

func (x tio) Limit() string { return "7 defined over " + x.impl.Limit() }

func test_tio() {
	x := tio{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_tio(x).Get("a"), b.Limit())
	fmt.Println(7, s, x.hits)
}

// tpath: an embedded interface, overridden by a pointer and by a value receiver.
type tpath struct {
	base
	n int
}

func (x *tpath) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x tpath) Limit() string        { return "8 over " + x.base.Limit() }

type outer_tpath struct{ *tpath }

func test_tpath() {
	x := &tpath{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_tpath{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(8, s, x.n, len(x.base.(mem)))
}

// thash: an embedded struct, a value method overridden by value and another by pointer.
type thash struct {
	impl
	n int
}

func (x thash) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *thash) Limit() string      { x.n++; return "9 limit" }

type outer_thash struct{ thash }

func test_thash() {
	x := &thash{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_thash{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(9, s, x.n, x.hits, o.n, o.hits)
}

// tlog: a pointer embed, two methods overridden by value.
type tlog struct{ *impl }

func (x tlog) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tlog) Extra() string       { return "10 extra" }

func test_tlog() {
	x := tlog{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(10, s, x.hits)
}

// truntime: defined over a struct that promotes, one method of its own.
type src_truntime struct{ *impl }

func (s src_truntime) Get(k string) string { return "src " + s.impl.Get(k) }

type truntime src_truntime

func (x truntime) Limit() string { return "11 defined over " + x.impl.Limit() }

func test_truntime() {
	x := truntime{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_truntime(x).Get("a"), b.Limit())
	fmt.Println(11, s, x.hits)
}

// tcrypto: an embedded interface, overridden by a pointer and by a value receiver.
type tcrypto struct {
	base
	n int
}

func (x *tcrypto) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x tcrypto) Limit() string        { return "12 over " + x.base.Limit() }

type outer_tcrypto struct{ *tcrypto }

func test_tcrypto() {
	x := &tcrypto{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_tcrypto{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(12, s, x.n, len(x.base.(mem)))
}

// tnet: an embedded struct, a value method overridden by value and another by pointer.
type tnet struct {
	impl
	n int
}

func (x tnet) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tnet) Limit() string      { x.n++; return "13 limit" }

type outer_tnet struct{ tnet }

func test_tnet() {
	x := &tnet{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_tnet{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(13, s, x.n, x.hits, o.n, o.hits)
}

// tinternal: a pointer embed, two methods overridden by value.
type tinternal struct{ *impl }

func (x tinternal) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tinternal) Extra() string       { return "14 extra" }

func test_tinternal() {
	x := tinternal{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(14, s, x.hits)
}

// timage: defined over a struct that promotes, one method of its own.
type src_timage struct{ *impl }

func (s src_timage) Get(k string) string { return "src " + s.impl.Get(k) }

type timage src_timage

func (x timage) Limit() string { return "15 defined over " + x.impl.Limit() }

func test_timage() {
	x := timage{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_timage(x).Get("a"), b.Limit())
	fmt.Println(15, s, x.hits)
}

func main() {
	test_tunicode()
	test_tcontainer()
	test_tencoding()
	test_ttext()
	test_tsync()
	test_tmath()
	test_tos()
	test_tio()
	test_tpath()
	test_thash()
	test_tlog()
	test_truntime()
	test_tcrypto()
	test_tnet()
	test_tinternal()
	test_timage()
	s := store.New()
	p := s.Put("a", "1")
	g := s.Get("a")
	d1, d2, d3 := store.Direct()
	fmt.Println("store", p, g, s.Get("zz"), store.Count(s), d1, d2, d3)
	n := depot.New("abc")
	nm := n.Name()
	e1, e2, e3, e4 := depot.Direct()
	fmt.Println("depot", nm, n.Size(), n.Size(), e1, e2, e3, e4)
	fmt.Println(rand.New(rand.NewSource(1)).Intn(1), utf8.RuneLen('é'))
}
