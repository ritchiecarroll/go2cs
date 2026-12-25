package main

import (
	"container/list"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"image/color"
	"io/fs"
	"math/bits"
	"net/url"
	"path/filepath"
	"runtime/debug"
	"sync/atomic"
	"text/tabwriter"
	"unicode/utf8"

	"P3EG/cache"
	"P3EG/depot"
	"P3EG/store"
)

type kv interface {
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

var _ = debug.FreeOSMemory

type one interface{ Get(k string) string }

// Promoted methods whose signatures name two of the types above.
type pal interface {
	Twin(o *unicode) *math
	Same(m math) math
	All(us ...*unicode) map[string]math
}

type palImpl struct{}

func (palImpl) Twin(o *unicode) *math { return &math{kv: o.kv, n: o.n + 1} }
func (palImpl) Same(m math) math      { m.n *= 2; return m }
func (palImpl) All(us ...*unicode) map[string]math {
	out := map[string]math{}
	for _, u := range us {
		out[u.Limit()] = math{kv: u.kv, n: u.n}
	}
	return out
}

type host struct {
	pal
	k int
}

func (h *host) Own(u *unicode) int { return u.n + h.k }

type hostPtr struct{ *host }

type hostDef host

func testHost() {
	u := &unicode{kv: mem{}, n: 3}
	h := &host{pal: palImpl{}, k: 4}
	var p pal = h
	hp := hostPtr{h}
	hd := hostDef(*h)
	t := h.Twin(u)
	f := hp.Twin
	all := hp.All(u, u)
	fmt.Println("host", t.n, p.Same(*t).n, h.Own(u), hp.Own(u), f(u).n, len(all), all["0 over mem"].n, hd.Same(*t).n, hd.pal.Twin(u).n)
}

func useOne[O one](o O) string { return o.Get("u") }

func use[B kv](b B) string { return fmt.Sprint(b.Get("g"), "|", b.Put("p", "q"), "|", b.Limit()) }
func viaIface(b kv) string { return fmt.Sprint(b.Get("i"), "|", b.Put("p", "q"), "|", b.Limit()) }

// unicode: an embedded interface, overridden by a pointer and by a value receiver.
type unicode struct {
	kv
	n int
}

func (x *unicode) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x unicode) Limit() string        { return "0 over " + x.kv.Limit() }

type outer_unicode struct{ *unicode }

func test_unicode() {
	x := &unicode{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_unicode{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(0, s, x.n, len(x.kv.(mem)))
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
	var b kv = x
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
	var b kv = x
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
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_text(x).Get("a"), b.Limit())
	fmt.Println(3, s, x.hits)
}

// sync: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type sync struct {
	one
	n int
}

func (x *sync) Get(k string) string { x.n++; return "4 over " + x.one.Get(k) }

type val_sync struct{ one }

func (x val_sync) Get(k string) string { return "4 value " + x.one.Get(k) }

func test_sync() {
	x := &sync{one: mem{"a": "1"}}
	var o one = x
	var v one = val_sync{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(4, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// math: an embedded interface, overridden by a pointer and by a value receiver.
type math struct {
	kv
	n int
}

func (x *math) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x math) Limit() string        { return "5 over " + x.kv.Limit() }

type outer_math struct{ *math }

func test_math() {
	x := &math{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_math{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(5, s, x.n, len(x.kv.(mem)))
}

// io: an embedded struct, a value method overridden by value and another by pointer.
type io struct {
	impl
	n int
}

func (x io) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *io) Limit() string      { x.n++; return "6 limit" }

type outer_io struct{ io }

func test_io() {
	x := &io{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_io{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(6, s, x.n, x.hits, o.n, o.hits)
}

// path: a pointer embed, two methods overridden by value.
type path struct{ *impl }

func (x path) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x path) Extra() string       { return "7 extra" }

func test_path() {
	x := path{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(7, s, x.hits)
}

// hash: defined over a struct that promotes, one method of its own.
type src_hash struct{ *impl }

func (s src_hash) Get(k string) string { return "src " + s.impl.Get(k) }

type hash src_hash

func (x hash) Limit() string { return "8 defined over " + x.impl.Limit() }

func test_hash() {
	x := hash{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_hash(x).Get("a"), b.Limit())
	fmt.Println(8, s, x.hits)
}

// image: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type image struct {
	one
	n int
}

func (x *image) Get(k string) string { x.n++; return "9 over " + x.one.Get(k) }

type val_image struct{ one }

func (x val_image) Get(k string) string { return "9 value " + x.one.Get(k) }

func test_image() {
	x := &image{one: mem{"a": "1"}}
	var o one = x
	var v one = val_image{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(9, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// runtime: an embedded interface, overridden by a pointer and by a value receiver.
type runtime struct {
	kv
	n int
}

func (x *runtime) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x runtime) Limit() string        { return "10 over " + x.kv.Limit() }

type outer_runtime struct{ *runtime }

func test_runtime() {
	x := &runtime{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_runtime{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(10, s, x.n, len(x.kv.(mem)))
}

// net: an embedded struct, a value method overridden by value and another by pointer.
type net struct {
	impl
	n int
}

func (x net) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *net) Limit() string      { x.n++; return "11 limit" }

type outer_net struct{ net }

func test_net() {
	x := &net{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_net{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(11, s, x.n, x.hits, o.n, o.hits)
}

// os: a pointer embed, two methods overridden by value.
type os struct{ *impl }

func (x os) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x os) Extra() string       { return "12 extra" }

func test_os() {
	x := os{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(12, s, x.hits)
}

// log: defined over a struct that promotes, one method of its own.
type src_log struct{ *impl }

func (s src_log) Get(k string) string { return "src " + s.impl.Get(k) }

type log src_log

func (x log) Limit() string { return "13 defined over " + x.impl.Limit() }

func test_log() {
	x := log{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_log(x).Get("a"), b.Limit())
	fmt.Println(13, s, x.hits)
}

// crypto: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type crypto struct {
	one
	n int
}

func (x *crypto) Get(k string) string { x.n++; return "14 over " + x.one.Get(k) }

type val_crypto struct{ one }

func (x val_crypto) Get(k string) string { return "14 value " + x.one.Get(k) }

func test_crypto() {
	x := &crypto{one: mem{"a": "1"}}
	var o one = x
	var v one = val_crypto{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(14, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// internal: an embedded interface, overridden by a pointer and by a value receiver.
type internal struct {
	kv
	n int
}

func (x *internal) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x internal) Limit() string        { return "15 over " + x.kv.Limit() }

type outer_internal struct{ *internal }

func test_internal() {
	x := &internal{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_internal{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(15, s, x.n, len(x.kv.(mem)))
}

// strings: an embedded struct, a value method overridden by value and another by pointer.
type strings struct {
	impl
	n int
}

func (x strings) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *strings) Limit() string      { x.n++; return "16 limit" }

type outer_strings struct{ strings }

func test_strings() {
	x := &strings{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_strings{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(16, s, x.n, x.hits, o.n, o.hits)
}

// time: a pointer embed, two methods overridden by value.
type time struct{ *impl }

func (x time) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x time) Extra() string       { return "17 extra" }

func test_time() {
	x := time{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(17, s, x.hits)
}

// sort: defined over a struct that promotes, one method of its own.
type src_sort struct{ *impl }

func (s src_sort) Get(k string) string { return "src " + s.impl.Get(k) }

type sort src_sort

func (x sort) Limit() string { return "18 defined over " + x.impl.Limit() }

func test_sort() {
	x := sort{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_sort(x).Get("a"), b.Limit())
	fmt.Println(18, s, x.hits)
}

// errors: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type errors struct {
	one
	n int
}

func (x *errors) Get(k string) string { x.n++; return "19 over " + x.one.Get(k) }

type val_errors struct{ one }

func (x val_errors) Get(k string) string { return "19 value " + x.one.Get(k) }

func test_errors() {
	x := &errors{one: mem{"a": "1"}}
	var o one = x
	var v one = val_errors{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(19, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

func main() {
	test_unicode()
	test_container()
	test_encoding()
	test_text()
	test_sync()
	test_math()
	test_io()
	test_path()
	test_hash()
	test_image()
	test_runtime()
	test_net()
	test_os()
	test_log()
	test_crypto()
	test_internal()
	test_strings()
	test_time()
	test_sort()
	test_errors()
	s := store.New()
	p := s.Put("a", "1")
	g := s.Get("a")
	d1, d2, d3 := store.Direct()
	fmt.Println("store", p, g, s.Get("zz"), store.Count(s), d1, d2, d3, store.Chain())
	n := depot.New("abc")
	nm := n.Name()
	e1, e2, e3, e4 := depot.Direct()
	fmt.Println("depot", nm, n.Size(), n.Size(), e1, e2, e3, e4)
	testHost()
	c := cache.New()
	c1, c2 := cache.Direct()
	fmt.Println("cache", c.Get("a"), c.Get("b"), cache.NewValue().Get("a"), c1, c2)
	var at atomic.Int32
	at.Add(2)
	fmt.Println(list.New().Len(), hex.EncodeToString([]byte{1}), fnv.New32().Size(), color.Black.Y, fs.ValidPath("a"), bits.Len(8), url.PathEscape("a b"), filepath.Base("a/b"), at.Load(), tabwriter.Escape, utf8.RuneLen('é'))
}
