package main

import (
	"fmt"
	"math/rand"
	"unicode/utf8"

	"P3EA/depot"
	"P3EA/store"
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

// unicode: an embedded interface, overridden by a pointer and by a value receiver.
type unicode struct {
	base
	n int
}

func (x *unicode) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x unicode) Limit() string        { return "0 over " + x.base.Limit() }

type outer_unicode struct{ *unicode }

func test_unicode() {
	x := &unicode{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_unicode{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(0, s, x.n, len(x.base.(mem)))
}

// container: an embedded struct, a value method overridden by value and another by pointer.
type container struct {
	impl
	n int
}

func (x container) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *container) Limit() string      { x.n++; return "1 limit" }

type outer_container struct{ container }

func test_container() {
	x := &container{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_container{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(1, s, x.n, x.hits, o.n, o.hits)
}

// encoding: a pointer embed, two methods overridden by value.
type encoding struct{ *impl }

func (x encoding) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x encoding) Extra() string       { return "2 extra" }

func test_encoding() {
	x := encoding{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(2, s, x.hits)
}

// text: defined over a struct that promotes, one method of its own.
type src_text struct{ *impl }

func (s src_text) Get(k string) string { return "src " + s.impl.Get(k) }

type text src_text

func (x text) Limit() string { return "3 defined over " + x.impl.Limit() }

func test_text() {
	x := text{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_text(x).Get("a"), b.Limit())
	fmt.Println(3, s, x.hits)
}

// sync: an embedded interface, overridden by a pointer and by a value receiver.
type sync struct {
	base
	n int
}

func (x *sync) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x sync) Limit() string        { return "4 over " + x.base.Limit() }

type outer_sync struct{ *sync }

func test_sync() {
	x := &sync{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_sync{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(4, s, x.n, len(x.base.(mem)))
}

// math: an embedded struct, a value method overridden by value and another by pointer.
type math struct {
	impl
	n int
}

func (x math) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *math) Limit() string      { x.n++; return "5 limit" }

type outer_math struct{ math }

func test_math() {
	x := &math{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_math{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(5, s, x.n, x.hits, o.n, o.hits)
}

// os: a pointer embed, two methods overridden by value.
type os struct{ *impl }

func (x os) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x os) Extra() string       { return "6 extra" }

func test_os() {
	x := os{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(6, s, x.hits)
}

// io: defined over a struct that promotes, one method of its own.
type src_io struct{ *impl }

func (s src_io) Get(k string) string { return "src " + s.impl.Get(k) }

type io src_io

func (x io) Limit() string { return "7 defined over " + x.impl.Limit() }

func test_io() {
	x := io{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_io(x).Get("a"), b.Limit())
	fmt.Println(7, s, x.hits)
}

// path: an embedded interface, overridden by a pointer and by a value receiver.
type path struct {
	base
	n int
}

func (x *path) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x path) Limit() string        { return "8 over " + x.base.Limit() }

type outer_path struct{ *path }

func test_path() {
	x := &path{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_path{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(8, s, x.n, len(x.base.(mem)))
}

// hash: an embedded struct, a value method overridden by value and another by pointer.
type hash struct {
	impl
	n int
}

func (x hash) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *hash) Limit() string      { x.n++; return "9 limit" }

type outer_hash struct{ hash }

func test_hash() {
	x := &hash{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_hash{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(9, s, x.n, x.hits, o.n, o.hits)
}

// log: a pointer embed, two methods overridden by value.
type log struct{ *impl }

func (x log) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x log) Extra() string       { return "10 extra" }

func test_log() {
	x := log{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(10, s, x.hits)
}

// runtime: defined over a struct that promotes, one method of its own.
type src_runtime struct{ *impl }

func (s src_runtime) Get(k string) string { return "src " + s.impl.Get(k) }

type runtime src_runtime

func (x runtime) Limit() string { return "11 defined over " + x.impl.Limit() }

func test_runtime() {
	x := runtime{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_runtime(x).Get("a"), b.Limit())
	fmt.Println(11, s, x.hits)
}

// crypto: an embedded interface, overridden by a pointer and by a value receiver.
type crypto struct {
	base
	n int
}

func (x *crypto) Put(k, v string) int { x.n++; return x.base.Put(k, "["+v+"]") * 100 }
func (x crypto) Limit() string        { return "12 over " + x.base.Limit() }

type outer_crypto struct{ *crypto }

func test_crypto() {
	x := &crypto{base: mem{}}
	var b base = x
	f := x.Limit
	g := b.Put
	o := outer_crypto{x}
	var a any = x
	_, ok := a.(base)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(12, s, x.n, len(x.base.(mem)))
}

// net: an embedded struct, a value method overridden by value and another by pointer.
type net struct {
	impl
	n int
}

func (x net) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *net) Limit() string      { x.n++; return "13 limit" }

type outer_net struct{ net }

func test_net() {
	x := &net{impl: impl{tag: "t"}}
	var b base = x
	o := &outer_net{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(13, s, x.n, x.hits, o.n, o.hits)
}

// internal: a pointer embed, two methods overridden by value.
type internal struct{ *impl }

func (x internal) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x internal) Extra() string       { return "14 extra" }

func test_internal() {
	x := internal{&impl{tag: "p"}}
	var b base = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(14, s, x.hits)
}

// image: defined over a struct that promotes, one method of its own.
type src_image struct{ *impl }

func (s src_image) Get(k string) string { return "src " + s.impl.Get(k) }

type image src_image

func (x image) Limit() string { return "15 defined over " + x.impl.Limit() }

func test_image() {
	x := image{&impl{tag: "d"}}
	var b base = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_image(x).Get("a"), b.Limit())
	fmt.Println(15, s, x.hits)
}

func main() {
	test_unicode()
	test_container()
	test_encoding()
	test_text()
	test_sync()
	test_math()
	test_os()
	test_io()
	test_path()
	test_hash()
	test_log()
	test_runtime()
	test_crypto()
	test_net()
	test_internal()
	test_image()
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
