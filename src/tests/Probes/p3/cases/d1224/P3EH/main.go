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

	"P3EH/cache"
	"P3EH/depot"
	"P3EH/store"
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
	Twin(o *tunicode) *tmath
	Same(m tmath) tmath
	All(us ...*tunicode) map[string]tmath
}

type palImpl struct{}

func (palImpl) Twin(o *tunicode) *tmath { return &tmath{kv: o.kv, n: o.n + 1} }
func (palImpl) Same(m tmath) tmath      { m.n *= 2; return m }
func (palImpl) All(us ...*tunicode) map[string]tmath {
	out := map[string]tmath{}
	for _, u := range us {
		out[u.Limit()] = tmath{kv: u.kv, n: u.n}
	}
	return out
}

type host struct {
	pal
	k int
}

func (h *host) Own(u *tunicode) int { return u.n + h.k }

type hostPtr struct{ *host }

type hostDef host

func testHost() {
	u := &tunicode{kv: mem{}, n: 3}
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

// tunicode: an embedded interface, overridden by a pointer and by a value receiver.
type tunicode struct {
	kv
	n int
}

func (x *tunicode) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x tunicode) Limit() string        { return "0 over " + x.kv.Limit() }

type outer_tunicode struct{ *tunicode }

func test_tunicode() {
	x := &tunicode{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_tunicode{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(0, s, x.n, len(x.kv.(mem)))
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
	var b kv = x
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
	var b kv = x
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
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_ttext(x).Get("a"), b.Limit())
	fmt.Println(3, s, x.hits)
}

// tsync: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type tsync struct {
	one
	n int
}

func (x *tsync) Get(k string) string { x.n++; return "4 over " + x.one.Get(k) }

type val_tsync struct{ one }

func (x val_tsync) Get(k string) string { return "4 value " + x.one.Get(k) }

func test_tsync() {
	x := &tsync{one: mem{"a": "1"}}
	var o one = x
	var v one = val_tsync{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(4, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// tmath: an embedded interface, overridden by a pointer and by a value receiver.
type tmath struct {
	kv
	n int
}

func (x *tmath) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x tmath) Limit() string        { return "5 over " + x.kv.Limit() }

type outer_tmath struct{ *tmath }

func test_tmath() {
	x := &tmath{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_tmath{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(5, s, x.n, len(x.kv.(mem)))
}

// tio: an embedded struct, a value method overridden by value and another by pointer.
type tio struct {
	impl
	n int
}

func (x tio) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tio) Limit() string      { x.n++; return "6 limit" }

type outer_tio struct{ tio }

func test_tio() {
	x := &tio{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_tio{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(6, s, x.n, x.hits, o.n, o.hits)
}

// tpath: a pointer embed, two methods overridden by value.
type tpath struct{ *impl }

func (x tpath) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tpath) Extra() string       { return "7 extra" }

func test_tpath() {
	x := tpath{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(7, s, x.hits)
}

// thash: defined over a struct that promotes, one method of its own.
type src_thash struct{ *impl }

func (s src_thash) Get(k string) string { return "src " + s.impl.Get(k) }

type thash src_thash

func (x thash) Limit() string { return "8 defined over " + x.impl.Limit() }

func test_thash() {
	x := thash{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_thash(x).Get("a"), b.Limit())
	fmt.Println(8, s, x.hits)
}

// timage: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type timage struct {
	one
	n int
}

func (x *timage) Get(k string) string { x.n++; return "9 over " + x.one.Get(k) }

type val_timage struct{ one }

func (x val_timage) Get(k string) string { return "9 value " + x.one.Get(k) }

func test_timage() {
	x := &timage{one: mem{"a": "1"}}
	var o one = x
	var v one = val_timage{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(9, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// truntime: an embedded interface, overridden by a pointer and by a value receiver.
type truntime struct {
	kv
	n int
}

func (x *truntime) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x truntime) Limit() string        { return "10 over " + x.kv.Limit() }

type outer_truntime struct{ *truntime }

func test_truntime() {
	x := &truntime{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_truntime{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(10, s, x.n, len(x.kv.(mem)))
}

// tnet: an embedded struct, a value method overridden by value and another by pointer.
type tnet struct {
	impl
	n int
}

func (x tnet) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tnet) Limit() string      { x.n++; return "11 limit" }

type outer_tnet struct{ tnet }

func test_tnet() {
	x := &tnet{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_tnet{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(11, s, x.n, x.hits, o.n, o.hits)
}

// tos: a pointer embed, two methods overridden by value.
type tos struct{ *impl }

func (x tos) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x tos) Extra() string       { return "12 extra" }

func test_tos() {
	x := tos{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(12, s, x.hits)
}

// tlog: defined over a struct that promotes, one method of its own.
type src_tlog struct{ *impl }

func (s src_tlog) Get(k string) string { return "src " + s.impl.Get(k) }

type tlog src_tlog

func (x tlog) Limit() string { return "13 defined over " + x.impl.Limit() }

func test_tlog() {
	x := tlog{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_tlog(x).Get("a"), b.Limit())
	fmt.Println(13, s, x.hits)
}

// tcrypto: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type tcrypto struct {
	one
	n int
}

func (x *tcrypto) Get(k string) string { x.n++; return "14 over " + x.one.Get(k) }

type val_tcrypto struct{ one }

func (x val_tcrypto) Get(k string) string { return "14 value " + x.one.Get(k) }

func test_tcrypto() {
	x := &tcrypto{one: mem{"a": "1"}}
	var o one = x
	var v one = val_tcrypto{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(14, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

// tinternal: an embedded interface, overridden by a pointer and by a value receiver.
type tinternal struct {
	kv
	n int
}

func (x *tinternal) Put(k, v string) int { x.n++; return x.kv.Put(k, "["+v+"]") * 100 }
func (x tinternal) Limit() string        { return "15 over " + x.kv.Limit() }

type outer_tinternal struct{ *tinternal }

func test_tinternal() {
	x := &tinternal{kv: mem{}}
	var b kv = x
	f := x.Limit
	g := b.Put
	o := outer_tinternal{x}
	var a any = x
	_, ok := a.(kv)
	s := fmt.Sprint(x.Put("a", "1"), x.Get("a"), x.Limit(), viaIface(x), use(x), f(), g("z", "9"), o.Limit(), o.Put("o", "1"), viaIface(o), ok)
	fmt.Println(15, s, x.n, len(x.kv.(mem)))
}

// tstrings: an embedded struct, a value method overridden by value and another by pointer.
type tstrings struct {
	impl
	n int
}

func (x tstrings) Get(k string) string { return "<" + x.impl.Get(k) + ">" }
func (x *tstrings) Limit() string      { x.n++; return "16 limit" }

type outer_tstrings struct{ tstrings }

func test_tstrings() {
	x := &tstrings{impl: impl{tag: "t"}}
	var b kv = x
	o := &outer_tstrings{*x}
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), o.Get("o"), o.Limit(), o.Extra(), viaIface(o))
	fmt.Println(16, s, x.n, x.hits, o.n, o.hits)
}

// ttime: a pointer embed, two methods overridden by value.
type ttime struct{ *impl }

func (x ttime) Get(k string) string { return "{" + x.impl.Get(k) + "}" }
func (x ttime) Extra() string       { return "17 extra" }

func test_ttime() {
	x := ttime{&impl{tag: "p"}}
	var b kv = x
	y := x
	var e interface{ Extra() string } = x
	s := fmt.Sprint(x.Get("a"), x.Put("a", "1"), x.Limit(), x.Extra(), viaIface(x), use(x), b.Get("b"), y.Put("c", "2"), e.Extra())
	fmt.Println(17, s, x.hits)
}

// tsort: defined over a struct that promotes, one method of its own.
type src_tsort struct{ *impl }

func (s src_tsort) Get(k string) string { return "src " + s.impl.Get(k) }

type tsort src_tsort

func (x tsort) Limit() string { return "18 defined over " + x.impl.Limit() }

func test_tsort() {
	x := tsort{&impl{tag: "d"}}
	var b kv = x
	s := fmt.Sprint(x.Get("a"), x.Limit(), x.Put("k", "v"), viaIface(x), use(x), src_tsort(x).Get("a"), b.Limit())
	fmt.Println(18, s, x.hits)
}

// terrors: an embedded interface, its one method overridden by a pointer receiver; a value twin.
type terrors struct {
	one
	n int
}

func (x *terrors) Get(k string) string { x.n++; return "19 over " + x.one.Get(k) }

type val_terrors struct{ one }

func (x val_terrors) Get(k string) string { return "19 value " + x.one.Get(k) }

func test_terrors() {
	x := &terrors{one: mem{"a": "1"}}
	var o one = x
	var v one = val_terrors{mem{"a": "2"}}
	f := o.Get
	var a any = x
	w, ok := a.(one)
	fmt.Println(19, o.Get("a"), x.Get("a"), v.Get("a"), f("a"), useOne(x), useOne(v), w.Get("a"), ok, x.n)
}

func main() {
	test_tunicode()
	test_tcontainer()
	test_tencoding()
	test_ttext()
	test_tsync()
	test_tmath()
	test_tio()
	test_tpath()
	test_thash()
	test_timage()
	test_truntime()
	test_tnet()
	test_tos()
	test_tlog()
	test_tcrypto()
	test_tinternal()
	test_tstrings()
	test_ttime()
	test_tsort()
	test_terrors()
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
