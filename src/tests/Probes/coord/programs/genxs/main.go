package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"genx/lib"
	"genx/mid"
)

var (
	_ = cmp.Compare[int]
	_ = errors.New
	_ = slices.Sort[[]int]
	_ = strings.Join
	_ = time.Second
	_ = netip.Addr{}
	_ = bytes.MinRead
	_ mid.Level
)

// ---- main's own types ----

type MyInt int

func (m MyInt) String() string     { return fmt.Sprintf("my%d", int(m)) }
func (m MyInt) Equal(o MyInt) bool { return m%2 == o%2 }

type Pt struct{ X, Y int }

func (p Pt) String() string  { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }
func (p Pt) Label() string   { return fmt.Sprintf("pt%d", p.X) }
func (p Pt) Equal(o Pt) bool { return p.X == o.X }

type Arr struct {
	a [2]int
	n int
}

type Op func(int) int

func (o Op) String() string { return fmt.Sprintf("op%d", o(1)) }

// Own embeds a lib type: Label is promoted on the value, Hit on the pointer.
type Own struct {
	lib.Base
	Rank int
}

type Cfg struct {
	s string
	n int
}

func (c *Cfg) Set(s string) { c.s = s; c.n++ }

var (
	pa, pb, pc       = &Pt{3, 4}, &Pt{1, 2}, &Pt{5, 6}
	opA, opB, opC    = Op(func(x int) int { return x + 2 }), Op(func(x int) int { return x * 5 }), Op(func(x int) int { return x - 1 })
	oa, ob, oc       = &Own{lib.Base{Name: "oa"}, 3}, &Own{lib.Base{Name: "ob"}, 1}, &Own{lib.Base{Name: "oc"}, 2}
	ba, bb, bc       = &lib.Base{Name: "ba"}, &lib.Base{Name: "bb"}, &lib.Base{Name: "bc"}
	hA, hB, hC       = lib.Handler(func(x int) int { return x + 7 }), lib.Handler(func(x int) int { return x * 9 }), lib.Handler(func(x int) int { return -x })
	bufA, bufB, bufC = bytes.NewBufferString("bufa"), bytes.NewBufferString("b"), bytes.NewBufferString("bufcc")
	ipA, ipB, ipC    = netip.MustParseAddr("10.0.0.3"), netip.MustParseAddr("10.0.0.1"), netip.MustParseAddr("::1")
)

// ---- constraints declared in main ----

type mainKey interface {
	comparable
	lib.Stringer
}

type hitter[T any] interface {
	*T
	Hit() int
}

// ---- main's generics calling lib's and mid's ----

func strs[T any](xs ...T) []string {
	return lib.Map(xs, func(v T) string { return fmt.Sprint(v) })
}

func boxOf[T any](v T, more ...T) *lib.Box[T] {
	b := lib.NewBox(v)
	for _, m := range more {
		b.Set(m)
	}
	return b
}

func lastOf[T any](xs ...T) lib.Opt[T] {
	if len(xs) == 0 {
		return lib.None[T]()
	}
	return lib.Some(xs[len(xs)-1])
}

func keyCount[K mainKey](xs ...K) int { return len(lib.Uniq(xs...)) }

func pairs[T, U any](t T, us ...U) []lib.Pair[T, U] {
	return lib.Map(us, func(u U) lib.Pair[T, U] { return lib.PairOf(t, u) })
}

func biggest[T cmp.Ordered](xs ...T) lib.Pair[T, T] {
	s := lib.Sorted(xs)
	return lib.PairOf(s[0], mid.Largest(xs[0], xs[1:]...))
}

func drainAll[T any](vs ...T) []T { return mid.Drain(lib.From(vs...)) }

func hitAll[T any, PT hitter[T]](xs []T) (n int) {
	for i := range xs {
		n += PT(&xs[i]).Hit()
	}
	return
}

// Shelf embeds lib.Box[T] by value; Counted embeds *lib.Stack[T] and overrides Push.
type Shelf[T any] struct {
	lib.Box[T]
	label string
}

func (s *Shelf[T]) Describe() string { return fmt.Sprint(s.label, ":", s.Get(), len(s.History())) }

type Counted[T any] struct {
	*lib.Stack[T]
	pushes int
}

func (c *Counted[T]) Push(v T) { c.pushes++; c.Stack.Push(v) }

// ring implements lib.Container[T] and lib.Source[T] in main.
type ring[T any] struct {
	vs []T
	i  int
}

func (r *ring[T]) Push(v T) { r.vs = append(r.vs, v) }
func (r *ring[T]) Len() int { return len(r.vs) }
func (r *ring[T]) Rest() int { return len(r.vs) - r.i }
func (r *ring[T]) Next() (v T, ok bool) {
	if r.i >= len(r.vs) {
		return
	}
	r.i++
	return r.vs[r.i-1], true
}

type IntBox = lib.Box[int]
type DurOpt = lib.Opt[time.Duration]
type PtPair = lib.Pair[Pt, *Pt]

func show(id int, label string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%05d %s | PANIC %v\n", id, label, e)
		}
	}()
	fmt.Printf("%05d %s | %s\n", id, label, f())
}

func u00370() string {
	n := lib.Named[Op]{opA}
	title := n.Title
	return fmt.Sprint(lib.Join[Op](opA, opB, opC), lib.Join[Op](), n.Title(), title(), mid.Strings[Op](opA, opB))
}

func u00376() string {
	n := lib.Named[lib.Handler]{hA}
	title := n.Title
	return fmt.Sprint(lib.Join[lib.Handler](hA, hB, hC), lib.Join[lib.Handler](), n.Title(), title(), mid.Strings[lib.Handler](hA, hB))
}

func u00377() string {
	n := lib.Named[mid.Rec]{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}}
	title := n.Title
	return fmt.Sprint(lib.Join[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}), lib.Join[mid.Rec](), n.Title(), title(), mid.Strings[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}))
}

func u00378() string {
	n := lib.Named[mid.Level]{mid.Level(3)}
	title := n.Title
	return fmt.Sprint(lib.Join[mid.Level](mid.Level(3), mid.Level(1), mid.Level(2)), lib.Join[mid.Level](), n.Title(), title(), mid.Strings[mid.Level](mid.Level(3), mid.Level(1)))
}

func u00379() string {
	n := lib.Named[time.Duration]{3 * time.Second}
	title := n.Title
	return fmt.Sprint(lib.Join[time.Duration](3 * time.Second, time.Millisecond, 2 * time.Minute), lib.Join[time.Duration](), n.Title(), title(), mid.Strings[time.Duration](3 * time.Second, time.Millisecond))
}

func u00381() string {
	n := lib.Named[netip.Addr]{ipA}
	title := n.Title
	return fmt.Sprint(lib.Join[netip.Addr](ipA, ipB, ipC), lib.Join[netip.Addr](), n.Title(), title(), mid.Strings[netip.Addr](ipA, ipB))
}

func u00399() string {
	order, n := mid.Count[*Pt](pa, pb, pa)
	return fmt.Sprint(order, n, keyCount[*Pt](pa, pb, pa, pc))
}

func u00401() string {
	order, n := mid.Count[*Own](oa, ob, oa)
	return fmt.Sprint(order, n, keyCount[*Own](oa, ob, oa, oc))
}

func u00402() string {
	order, n := mid.Count[lib.ID](lib.ID(3), lib.ID(11), lib.ID(3))
	return fmt.Sprint(order, n, keyCount[lib.ID](lib.ID(3), lib.ID(11), lib.ID(3), lib.ID(2)))
}

func u00403() string {
	order, n := mid.Count[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{3, 4})
	return fmt.Sprint(order, n, keyCount[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{3, 4}, lib.Point{}))
}

func u00404() string {
	order, n := mid.Count[*lib.Base](ba, bb, ba)
	return fmt.Sprint(order, n, keyCount[*lib.Base](ba, bb, ba, bc))
}

func u00405() string {
	order, n := mid.Count[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	return fmt.Sprint(order, n, keyCount[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Base: lib.Base{Name: "t"}}))
}

func u00406() string {
	order, n := mid.Count[mid.Level](mid.Level(3), mid.Level(1), mid.Level(3))
	return fmt.Sprint(order, n, keyCount[mid.Level](mid.Level(3), mid.Level(1), mid.Level(3), mid.Level(2)))
}

func u00407() string {
	order, n := mid.Count[time.Duration](3 * time.Second, time.Millisecond, 3 * time.Second)
	return fmt.Sprint(order, n, keyCount[time.Duration](3 * time.Second, time.Millisecond, 3 * time.Second, 2 * time.Minute))
}

func u00408() string {
	order, n := mid.Count[*bytes.Buffer](bufA, bufB, bufA)
	return fmt.Sprint(order, n, keyCount[*bytes.Buffer](bufA, bufB, bufA, bufC))
}

func u00409() string {
	order, n := mid.Count[netip.Addr](ipA, ipB, ipA)
	return fmt.Sprint(order, n, keyCount[netip.Addr](ipA, ipB, ipA, ipC))
}

func main() {
	show(370, "stringer Op", u00370)
	show(376, "stringer lib.Handler", u00376)
	show(377, "stringer mid.Rec", u00377)
	show(378, "stringer mid.Level", u00378)
	show(379, "stringer Duration", u00379)
	show(381, "stringer netip.Addr", u00381)
	show(399, "keyed in mid and main *Pt", u00399)
	show(401, "keyed in mid and main *Own", u00401)
	show(402, "keyed in mid and main lib.ID", u00402)
	show(403, "keyed in mid and main lib.Point", u00403)
	show(404, "keyed in mid and main *lib.Base", u00404)
	show(405, "keyed in mid and main mid.Rec", u00405)
	show(406, "keyed in mid and main mid.Level", u00406)
	show(407, "keyed in mid and main Duration", u00407)
	show(408, "keyed in mid and main *Buffer", u00408)
	show(409, "keyed in mid and main netip.Addr", u00409)
}
