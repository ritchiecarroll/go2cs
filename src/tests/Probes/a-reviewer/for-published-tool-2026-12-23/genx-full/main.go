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

func u00001() string {
	b := lib.NewBox[int](3)
	get := b.Get
	b.Set(1)
	set := b.Set
	set(2)
	b.Put("k", 3).Put("j", 1)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v int) int { return v })
	b.Tag = "t"
	c := *b
	c.Set(3)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[int]))
}

func u00002() string {
	b := lib.NewBox[string]("b")
	get := b.Get
	b.Set("a")
	set := b.Set
	set("c")
	b.Put("k", "b").Put("j", "a")
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v string) string { return v })
	b.Tag = "t"
	c := *b
	c.Set("b")
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[string]))
}

func u00003() string {
	b := lib.NewBox[MyInt](MyInt(3))
	get := b.Get
	b.Set(MyInt(1))
	set := b.Set
	set(MyInt(2))
	b.Put("k", MyInt(3)).Put("j", MyInt(1))
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v MyInt) MyInt { return v })
	b.Tag = "t"
	c := *b
	c.Set(MyInt(3))
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[MyInt]))
}

func u00004() string {
	b := lib.NewBox[Pt](Pt{3, 4})
	get := b.Get
	b.Set(Pt{1, 2})
	set := b.Set
	set(Pt{5, 6})
	b.Put("k", Pt{3, 4}).Put("j", Pt{1, 2})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v Pt) Pt { return v })
	b.Tag = "t"
	c := *b
	c.Set(Pt{3, 4})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[Pt]))
}

func u00005() string {
	b := lib.NewBox[Arr](Arr{[2]int{3, 4}, 1})
	get := b.Get
	b.Set(Arr{[2]int{1, 2}, 2})
	set := b.Set
	set(Arr{n: 3})
	b.Put("k", Arr{[2]int{3, 4}, 1}).Put("j", Arr{[2]int{1, 2}, 2})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v Arr) Arr { return v })
	b.Tag = "t"
	c := *b
	c.Set(Arr{[2]int{3, 4}, 1})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[Arr]))
}

func u00006() string {
	b := lib.NewBox[*Pt](pa)
	get := b.Get
	b.Set(pb)
	set := b.Set
	set(pc)
	b.Put("k", pa).Put("j", pb)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v *Pt) *Pt { return v })
	b.Tag = "t"
	c := *b
	c.Set(pa)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[*Pt]))
}

func u00007() string {
	b := lib.NewBox[Op](opA)
	get := b.Get
	b.Set(opB)
	set := b.Set
	set(opC)
	b.Put("k", opA).Put("j", opB)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v Op) Op { return v })
	b.Tag = "t"
	c := *b
	c.Set(opA)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[Op]))
}

func u00008() string {
	b := lib.NewBox[Own](Own{lib.Base{Name: "a"}, 3})
	get := b.Get
	b.Set(Own{lib.Base{Name: "b"}, 1})
	set := b.Set
	set(Own{Rank: 2})
	b.Put("k", Own{lib.Base{Name: "a"}, 3}).Put("j", Own{lib.Base{Name: "b"}, 1})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v Own) Own { return v })
	b.Tag = "t"
	c := *b
	c.Set(Own{lib.Base{Name: "a"}, 3})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[Own]))
}

func u00009() string {
	b := lib.NewBox[*Own](oa)
	get := b.Get
	b.Set(ob)
	set := b.Set
	set(oc)
	b.Put("k", oa).Put("j", ob)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v *Own) *Own { return v })
	b.Tag = "t"
	c := *b
	c.Set(oa)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[*Own]))
}

func u00010() string {
	b := lib.NewBox[lib.ID](lib.ID(3))
	get := b.Get
	b.Set(lib.ID(11))
	set := b.Set
	set(lib.ID(2))
	b.Put("k", lib.ID(3)).Put("j", lib.ID(11))
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.ID) lib.ID { return v })
	b.Tag = "t"
	c := *b
	c.Set(lib.ID(3))
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.ID]))
}

func u00011() string {
	b := lib.NewBox[lib.Point](lib.Point{3, 4})
	get := b.Get
	b.Set(lib.Point{1, 2})
	set := b.Set
	set(lib.Point{})
	b.Put("k", lib.Point{3, 4}).Put("j", lib.Point{1, 2})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.Point) lib.Point { return v })
	b.Tag = "t"
	c := *b
	c.Set(lib.Point{3, 4})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.Point]))
}

func u00012() string {
	b := lib.NewBox[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1})
	get := b.Get
	b.Set(lib.Grid{Cells: [2]int{1, 2}})
	set := b.Set
	set(lib.Grid{N: 3})
	b.Put("k", lib.Grid{Cells: [2]int{3, 4}, N: 1}).Put("j", lib.Grid{Cells: [2]int{1, 2}})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.Grid) lib.Grid { return v })
	b.Tag = "t"
	c := *b
	c.Set(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.Grid]))
}

func u00013() string {
	b := lib.NewBox[*lib.Base](ba)
	get := b.Get
	b.Set(bb)
	set := b.Set
	set(bc)
	b.Put("k", ba).Put("j", bb)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v *lib.Base) *lib.Base { return v })
	b.Tag = "t"
	c := *b
	c.Set(ba)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[*lib.Base]))
}

func u00014() string {
	b := lib.NewBox[lib.Handler](hA)
	get := b.Get
	b.Set(hB)
	set := b.Set
	set(hC)
	b.Put("k", hA).Put("j", hB)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.Handler) lib.Handler { return v })
	b.Tag = "t"
	c := *b
	c.Set(hA)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.Handler]))
}

func u00015() string {
	b := lib.NewBox[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	get := b.Get
	b.Set(mid.Rec{Code: 1})
	set := b.Set
	set(mid.Rec{Base: lib.Base{Name: "t"}})
	b.Put("k", mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}).Put("j", mid.Rec{Code: 1})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v mid.Rec) mid.Rec { return v })
	b.Tag = "t"
	c := *b
	c.Set(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[mid.Rec]))
}

func u00016() string {
	b := lib.NewBox[mid.Level](mid.Level(3))
	get := b.Get
	b.Set(mid.Level(1))
	set := b.Set
	set(mid.Level(2))
	b.Put("k", mid.Level(3)).Put("j", mid.Level(1))
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v mid.Level) mid.Level { return v })
	b.Tag = "t"
	c := *b
	c.Set(mid.Level(3))
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[mid.Level]))
}

func u00017() string {
	b := lib.NewBox[time.Duration](3 * time.Second)
	get := b.Get
	b.Set(time.Millisecond)
	set := b.Set
	set(2 * time.Minute)
	b.Put("k", 3 * time.Second).Put("j", time.Millisecond)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v time.Duration) time.Duration { return v })
	b.Tag = "t"
	c := *b
	c.Set(3 * time.Second)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[time.Duration]))
}

func u00018() string {
	b := lib.NewBox[*bytes.Buffer](bufA)
	get := b.Get
	b.Set(bufB)
	set := b.Set
	set(bufC)
	b.Put("k", bufA).Put("j", bufB)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v *bytes.Buffer) *bytes.Buffer { return v })
	b.Tag = "t"
	c := *b
	c.Set(bufA)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[*bytes.Buffer]))
}

func u00019() string {
	b := lib.NewBox[netip.Addr](ipA)
	get := b.Get
	b.Set(ipB)
	set := b.Set
	set(ipC)
	b.Put("k", ipA).Put("j", ipB)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v netip.Addr) netip.Addr { return v })
	b.Tag = "t"
	c := *b
	c.Set(ipA)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[netip.Addr]))
}

func u00020() string {
	b := lib.NewBox[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"})
	get := b.Get
	b.Set(lib.Pair[int, string]{1, "y"})
	set := b.Set
	set(lib.Pair[int, string]{})
	b.Put("k", lib.Pair[int, string]{3, "x"}).Put("j", lib.Pair[int, string]{1, "y"})
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.Pair[int, string]) lib.Pair[int, string] { return v })
	b.Tag = "t"
	c := *b
	c.Set(lib.Pair[int, string]{3, "x"})
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.Pair[int, string]]))
}

func u00021() string {
	b := lib.NewBox[lib.Opt[Pt]](lib.Some(Pt{3, 4}))
	get := b.Get
	b.Set(lib.None[Pt]())
	set := b.Set
	set(lib.Some(Pt{}))
	b.Put("k", lib.Some(Pt{3, 4})).Put("j", lib.None[Pt]())
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v lib.Opt[Pt]) lib.Opt[Pt] { return v })
	b.Tag = "t"
	c := *b
	c.Set(lib.Some(Pt{3, 4}))
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[lib.Opt[Pt]]))
}

func u00022() string {
	var s lib.Stack[int]
	_, ok0 := s.Pop()
	s.Push(3)
	push := s.Push
	push(1)
	(*lib.Stack[int]).Push(&s, 2)
	n := lib.Stack[int].Len(s)
	peek := lib.Stack[int].Peek
	top := peek(s)
	pop := (*lib.Stack[int]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(3, 3).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00023() string {
	var s lib.Stack[string]
	_, ok0 := s.Pop()
	s.Push("b")
	push := s.Push
	push("a")
	(*lib.Stack[string]).Push(&s, "c")
	n := lib.Stack[string].Len(s)
	peek := lib.Stack[string].Peek
	top := peek(s)
	pop := (*lib.Stack[string]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll("b", "b").Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00024() string {
	var s lib.Stack[MyInt]
	_, ok0 := s.Pop()
	s.Push(MyInt(3))
	push := s.Push
	push(MyInt(1))
	(*lib.Stack[MyInt]).Push(&s, MyInt(2))
	n := lib.Stack[MyInt].Len(s)
	peek := lib.Stack[MyInt].Peek
	top := peek(s)
	pop := (*lib.Stack[MyInt]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(MyInt(3), MyInt(3)).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00025() string {
	var s lib.Stack[Pt]
	_, ok0 := s.Pop()
	s.Push(Pt{3, 4})
	push := s.Push
	push(Pt{1, 2})
	(*lib.Stack[Pt]).Push(&s, Pt{5, 6})
	n := lib.Stack[Pt].Len(s)
	peek := lib.Stack[Pt].Peek
	top := peek(s)
	pop := (*lib.Stack[Pt]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(Pt{3, 4}, Pt{3, 4}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00026() string {
	var s lib.Stack[Arr]
	_, ok0 := s.Pop()
	s.Push(Arr{[2]int{3, 4}, 1})
	push := s.Push
	push(Arr{[2]int{1, 2}, 2})
	(*lib.Stack[Arr]).Push(&s, Arr{n: 3})
	n := lib.Stack[Arr].Len(s)
	peek := lib.Stack[Arr].Peek
	top := peek(s)
	pop := (*lib.Stack[Arr]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(Arr{[2]int{3, 4}, 1}, Arr{[2]int{3, 4}, 1}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00027() string {
	var s lib.Stack[*Pt]
	_, ok0 := s.Pop()
	s.Push(pa)
	push := s.Push
	push(pb)
	(*lib.Stack[*Pt]).Push(&s, pc)
	n := lib.Stack[*Pt].Len(s)
	peek := lib.Stack[*Pt].Peek
	top := peek(s)
	pop := (*lib.Stack[*Pt]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(pa, pa).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00028() string {
	var s lib.Stack[Op]
	_, ok0 := s.Pop()
	s.Push(opA)
	push := s.Push
	push(opB)
	(*lib.Stack[Op]).Push(&s, opC)
	n := lib.Stack[Op].Len(s)
	peek := lib.Stack[Op].Peek
	top := peek(s)
	pop := (*lib.Stack[Op]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(opA, opA).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00029() string {
	var s lib.Stack[Own]
	_, ok0 := s.Pop()
	s.Push(Own{lib.Base{Name: "a"}, 3})
	push := s.Push
	push(Own{lib.Base{Name: "b"}, 1})
	(*lib.Stack[Own]).Push(&s, Own{Rank: 2})
	n := lib.Stack[Own].Len(s)
	peek := lib.Stack[Own].Peek
	top := peek(s)
	pop := (*lib.Stack[Own]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "a"}, 3}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00030() string {
	var s lib.Stack[*Own]
	_, ok0 := s.Pop()
	s.Push(oa)
	push := s.Push
	push(ob)
	(*lib.Stack[*Own]).Push(&s, oc)
	n := lib.Stack[*Own].Len(s)
	peek := lib.Stack[*Own].Peek
	top := peek(s)
	pop := (*lib.Stack[*Own]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(oa, oa).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00031() string {
	var s lib.Stack[lib.ID]
	_, ok0 := s.Pop()
	s.Push(lib.ID(3))
	push := s.Push
	push(lib.ID(11))
	(*lib.Stack[lib.ID]).Push(&s, lib.ID(2))
	n := lib.Stack[lib.ID].Len(s)
	peek := lib.Stack[lib.ID].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.ID]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(lib.ID(3), lib.ID(3)).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00032() string {
	var s lib.Stack[lib.Point]
	_, ok0 := s.Pop()
	s.Push(lib.Point{3, 4})
	push := s.Push
	push(lib.Point{1, 2})
	(*lib.Stack[lib.Point]).Push(&s, lib.Point{})
	n := lib.Stack[lib.Point].Len(s)
	peek := lib.Stack[lib.Point].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.Point]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(lib.Point{3, 4}, lib.Point{3, 4}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00033() string {
	var s lib.Stack[lib.Grid]
	_, ok0 := s.Pop()
	s.Push(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	push := s.Push
	push(lib.Grid{Cells: [2]int{1, 2}})
	(*lib.Stack[lib.Grid]).Push(&s, lib.Grid{N: 3})
	n := lib.Stack[lib.Grid].Len(s)
	peek := lib.Stack[lib.Grid].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.Grid]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{3, 4}, N: 1}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00034() string {
	var s lib.Stack[*lib.Base]
	_, ok0 := s.Pop()
	s.Push(ba)
	push := s.Push
	push(bb)
	(*lib.Stack[*lib.Base]).Push(&s, bc)
	n := lib.Stack[*lib.Base].Len(s)
	peek := lib.Stack[*lib.Base].Peek
	top := peek(s)
	pop := (*lib.Stack[*lib.Base]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(ba, ba).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00035() string {
	var s lib.Stack[lib.Handler]
	_, ok0 := s.Pop()
	s.Push(hA)
	push := s.Push
	push(hB)
	(*lib.Stack[lib.Handler]).Push(&s, hC)
	n := lib.Stack[lib.Handler].Len(s)
	peek := lib.Stack[lib.Handler].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.Handler]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(hA, hA).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00036() string {
	var s lib.Stack[mid.Rec]
	_, ok0 := s.Pop()
	s.Push(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	push := s.Push
	push(mid.Rec{Code: 1})
	(*lib.Stack[mid.Rec]).Push(&s, mid.Rec{Base: lib.Base{Name: "t"}})
	n := lib.Stack[mid.Rec].Len(s)
	peek := lib.Stack[mid.Rec].Peek
	top := peek(s)
	pop := (*lib.Stack[mid.Rec]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00037() string {
	var s lib.Stack[mid.Level]
	_, ok0 := s.Pop()
	s.Push(mid.Level(3))
	push := s.Push
	push(mid.Level(1))
	(*lib.Stack[mid.Level]).Push(&s, mid.Level(2))
	n := lib.Stack[mid.Level].Len(s)
	peek := lib.Stack[mid.Level].Peek
	top := peek(s)
	pop := (*lib.Stack[mid.Level]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(mid.Level(3), mid.Level(3)).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00038() string {
	var s lib.Stack[time.Duration]
	_, ok0 := s.Pop()
	s.Push(3 * time.Second)
	push := s.Push
	push(time.Millisecond)
	(*lib.Stack[time.Duration]).Push(&s, 2 * time.Minute)
	n := lib.Stack[time.Duration].Len(s)
	peek := lib.Stack[time.Duration].Peek
	top := peek(s)
	pop := (*lib.Stack[time.Duration]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(3 * time.Second, 3 * time.Second).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00039() string {
	var s lib.Stack[*bytes.Buffer]
	_, ok0 := s.Pop()
	s.Push(bufA)
	push := s.Push
	push(bufB)
	(*lib.Stack[*bytes.Buffer]).Push(&s, bufC)
	n := lib.Stack[*bytes.Buffer].Len(s)
	peek := lib.Stack[*bytes.Buffer].Peek
	top := peek(s)
	pop := (*lib.Stack[*bytes.Buffer]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(bufA, bufA).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00040() string {
	var s lib.Stack[netip.Addr]
	_, ok0 := s.Pop()
	s.Push(ipA)
	push := s.Push
	push(ipB)
	(*lib.Stack[netip.Addr]).Push(&s, ipC)
	n := lib.Stack[netip.Addr].Len(s)
	peek := lib.Stack[netip.Addr].Peek
	top := peek(s)
	pop := (*lib.Stack[netip.Addr]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(ipA, ipA).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00041() string {
	var s lib.Stack[lib.Pair[int, string]]
	_, ok0 := s.Pop()
	s.Push(lib.Pair[int, string]{3, "x"})
	push := s.Push
	push(lib.Pair[int, string]{1, "y"})
	(*lib.Stack[lib.Pair[int, string]]).Push(&s, lib.Pair[int, string]{})
	n := lib.Stack[lib.Pair[int, string]].Len(s)
	peek := lib.Stack[lib.Pair[int, string]].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.Pair[int, string]]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{3, "x"}).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00042() string {
	var s lib.Stack[lib.Opt[Pt]]
	_, ok0 := s.Pop()
	s.Push(lib.Some(Pt{3, 4}))
	push := s.Push
	push(lib.None[Pt]())
	(*lib.Stack[lib.Opt[Pt]]).Push(&s, lib.Some(Pt{}))
	n := lib.Stack[lib.Opt[Pt]].Len(s)
	peek := lib.Stack[lib.Opt[Pt]].Peek
	top := peek(s)
	pop := (*lib.Stack[lib.Opt[Pt]]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll(lib.Some(Pt{3, 4}), lib.Some(Pt{3, 4})).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))
}

func u00043() string {
	c := lib.NewContainer[int](false)
	d := lib.NewContainer[int](true)
	n1 := lib.Fill(c, 3, 1)
	n2 := lib.Fill[int](d, 2)
	d.Push(3)
	out := ""
	for _, x := range []lib.Container[int]{c, d, &ring[int]{}} {
		switch v := x.(type) {
		case *lib.Stack[int]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[int]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, 1))
		}
	}
	_, isList := c.(*lib.List[int])
	push := d.Push
	push(1)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00044() string {
	c := lib.NewContainer[string](false)
	d := lib.NewContainer[string](true)
	n1 := lib.Fill(c, "b", "a")
	n2 := lib.Fill[string](d, "c")
	d.Push("b")
	out := ""
	for _, x := range []lib.Container[string]{c, d, &ring[string]{}} {
		switch v := x.(type) {
		case *lib.Stack[string]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[string]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, "a"))
		}
	}
	_, isList := c.(*lib.List[string])
	push := d.Push
	push("a")
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00045() string {
	c := lib.NewContainer[MyInt](false)
	d := lib.NewContainer[MyInt](true)
	n1 := lib.Fill(c, MyInt(3), MyInt(1))
	n2 := lib.Fill[MyInt](d, MyInt(2))
	d.Push(MyInt(3))
	out := ""
	for _, x := range []lib.Container[MyInt]{c, d, &ring[MyInt]{}} {
		switch v := x.(type) {
		case *lib.Stack[MyInt]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[MyInt]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, MyInt(1)))
		}
	}
	_, isList := c.(*lib.List[MyInt])
	push := d.Push
	push(MyInt(1))
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00046() string {
	c := lib.NewContainer[Pt](false)
	d := lib.NewContainer[Pt](true)
	n1 := lib.Fill(c, Pt{3, 4}, Pt{1, 2})
	n2 := lib.Fill[Pt](d, Pt{5, 6})
	d.Push(Pt{3, 4})
	out := ""
	for _, x := range []lib.Container[Pt]{c, d, &ring[Pt]{}} {
		switch v := x.(type) {
		case *lib.Stack[Pt]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[Pt]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, Pt{1, 2}))
		}
	}
	_, isList := c.(*lib.List[Pt])
	push := d.Push
	push(Pt{1, 2})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00047() string {
	c := lib.NewContainer[Arr](false)
	d := lib.NewContainer[Arr](true)
	n1 := lib.Fill(c, Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2})
	n2 := lib.Fill[Arr](d, Arr{n: 3})
	d.Push(Arr{[2]int{3, 4}, 1})
	out := ""
	for _, x := range []lib.Container[Arr]{c, d, &ring[Arr]{}} {
		switch v := x.(type) {
		case *lib.Stack[Arr]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[Arr]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, Arr{[2]int{1, 2}, 2}))
		}
	}
	_, isList := c.(*lib.List[Arr])
	push := d.Push
	push(Arr{[2]int{1, 2}, 2})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00048() string {
	c := lib.NewContainer[*Pt](false)
	d := lib.NewContainer[*Pt](true)
	n1 := lib.Fill(c, pa, pb)
	n2 := lib.Fill[*Pt](d, pc)
	d.Push(pa)
	out := ""
	for _, x := range []lib.Container[*Pt]{c, d, &ring[*Pt]{}} {
		switch v := x.(type) {
		case *lib.Stack[*Pt]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[*Pt]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, pb))
		}
	}
	_, isList := c.(*lib.List[*Pt])
	push := d.Push
	push(pb)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00049() string {
	c := lib.NewContainer[Op](false)
	d := lib.NewContainer[Op](true)
	n1 := lib.Fill(c, opA, opB)
	n2 := lib.Fill[Op](d, opC)
	d.Push(opA)
	out := ""
	for _, x := range []lib.Container[Op]{c, d, &ring[Op]{}} {
		switch v := x.(type) {
		case *lib.Stack[Op]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[Op]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, opB))
		}
	}
	_, isList := c.(*lib.List[Op])
	push := d.Push
	push(opB)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00050() string {
	c := lib.NewContainer[Own](false)
	d := lib.NewContainer[Own](true)
	n1 := lib.Fill(c, Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1})
	n2 := lib.Fill[Own](d, Own{Rank: 2})
	d.Push(Own{lib.Base{Name: "a"}, 3})
	out := ""
	for _, x := range []lib.Container[Own]{c, d, &ring[Own]{}} {
		switch v := x.(type) {
		case *lib.Stack[Own]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[Own]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, Own{lib.Base{Name: "b"}, 1}))
		}
	}
	_, isList := c.(*lib.List[Own])
	push := d.Push
	push(Own{lib.Base{Name: "b"}, 1})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00051() string {
	c := lib.NewContainer[*Own](false)
	d := lib.NewContainer[*Own](true)
	n1 := lib.Fill(c, oa, ob)
	n2 := lib.Fill[*Own](d, oc)
	d.Push(oa)
	out := ""
	for _, x := range []lib.Container[*Own]{c, d, &ring[*Own]{}} {
		switch v := x.(type) {
		case *lib.Stack[*Own]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[*Own]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, ob))
		}
	}
	_, isList := c.(*lib.List[*Own])
	push := d.Push
	push(ob)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00052() string {
	c := lib.NewContainer[lib.ID](false)
	d := lib.NewContainer[lib.ID](true)
	n1 := lib.Fill(c, lib.ID(3), lib.ID(11))
	n2 := lib.Fill[lib.ID](d, lib.ID(2))
	d.Push(lib.ID(3))
	out := ""
	for _, x := range []lib.Container[lib.ID]{c, d, &ring[lib.ID]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.ID]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.ID]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, lib.ID(11)))
		}
	}
	_, isList := c.(*lib.List[lib.ID])
	push := d.Push
	push(lib.ID(11))
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00053() string {
	c := lib.NewContainer[lib.Point](false)
	d := lib.NewContainer[lib.Point](true)
	n1 := lib.Fill(c, lib.Point{3, 4}, lib.Point{1, 2})
	n2 := lib.Fill[lib.Point](d, lib.Point{})
	d.Push(lib.Point{3, 4})
	out := ""
	for _, x := range []lib.Container[lib.Point]{c, d, &ring[lib.Point]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.Point]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.Point]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, lib.Point{1, 2}))
		}
	}
	_, isList := c.(*lib.List[lib.Point])
	push := d.Push
	push(lib.Point{1, 2})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00054() string {
	c := lib.NewContainer[lib.Grid](false)
	d := lib.NewContainer[lib.Grid](true)
	n1 := lib.Fill(c, lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}})
	n2 := lib.Fill[lib.Grid](d, lib.Grid{N: 3})
	d.Push(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	out := ""
	for _, x := range []lib.Container[lib.Grid]{c, d, &ring[lib.Grid]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.Grid]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.Grid]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, lib.Grid{Cells: [2]int{1, 2}}))
		}
	}
	_, isList := c.(*lib.List[lib.Grid])
	push := d.Push
	push(lib.Grid{Cells: [2]int{1, 2}})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00055() string {
	c := lib.NewContainer[*lib.Base](false)
	d := lib.NewContainer[*lib.Base](true)
	n1 := lib.Fill(c, ba, bb)
	n2 := lib.Fill[*lib.Base](d, bc)
	d.Push(ba)
	out := ""
	for _, x := range []lib.Container[*lib.Base]{c, d, &ring[*lib.Base]{}} {
		switch v := x.(type) {
		case *lib.Stack[*lib.Base]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[*lib.Base]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, bb))
		}
	}
	_, isList := c.(*lib.List[*lib.Base])
	push := d.Push
	push(bb)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00056() string {
	c := lib.NewContainer[lib.Handler](false)
	d := lib.NewContainer[lib.Handler](true)
	n1 := lib.Fill(c, hA, hB)
	n2 := lib.Fill[lib.Handler](d, hC)
	d.Push(hA)
	out := ""
	for _, x := range []lib.Container[lib.Handler]{c, d, &ring[lib.Handler]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.Handler]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.Handler]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, hB))
		}
	}
	_, isList := c.(*lib.List[lib.Handler])
	push := d.Push
	push(hB)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00057() string {
	c := lib.NewContainer[mid.Rec](false)
	d := lib.NewContainer[mid.Rec](true)
	n1 := lib.Fill(c, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1})
	n2 := lib.Fill[mid.Rec](d, mid.Rec{Base: lib.Base{Name: "t"}})
	d.Push(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	out := ""
	for _, x := range []lib.Container[mid.Rec]{c, d, &ring[mid.Rec]{}} {
		switch v := x.(type) {
		case *lib.Stack[mid.Rec]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[mid.Rec]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, mid.Rec{Code: 1}))
		}
	}
	_, isList := c.(*lib.List[mid.Rec])
	push := d.Push
	push(mid.Rec{Code: 1})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00058() string {
	c := lib.NewContainer[mid.Level](false)
	d := lib.NewContainer[mid.Level](true)
	n1 := lib.Fill(c, mid.Level(3), mid.Level(1))
	n2 := lib.Fill[mid.Level](d, mid.Level(2))
	d.Push(mid.Level(3))
	out := ""
	for _, x := range []lib.Container[mid.Level]{c, d, &ring[mid.Level]{}} {
		switch v := x.(type) {
		case *lib.Stack[mid.Level]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[mid.Level]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, mid.Level(1)))
		}
	}
	_, isList := c.(*lib.List[mid.Level])
	push := d.Push
	push(mid.Level(1))
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00059() string {
	c := lib.NewContainer[time.Duration](false)
	d := lib.NewContainer[time.Duration](true)
	n1 := lib.Fill(c, 3 * time.Second, time.Millisecond)
	n2 := lib.Fill[time.Duration](d, 2 * time.Minute)
	d.Push(3 * time.Second)
	out := ""
	for _, x := range []lib.Container[time.Duration]{c, d, &ring[time.Duration]{}} {
		switch v := x.(type) {
		case *lib.Stack[time.Duration]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[time.Duration]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, time.Millisecond))
		}
	}
	_, isList := c.(*lib.List[time.Duration])
	push := d.Push
	push(time.Millisecond)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00060() string {
	c := lib.NewContainer[*bytes.Buffer](false)
	d := lib.NewContainer[*bytes.Buffer](true)
	n1 := lib.Fill(c, bufA, bufB)
	n2 := lib.Fill[*bytes.Buffer](d, bufC)
	d.Push(bufA)
	out := ""
	for _, x := range []lib.Container[*bytes.Buffer]{c, d, &ring[*bytes.Buffer]{}} {
		switch v := x.(type) {
		case *lib.Stack[*bytes.Buffer]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[*bytes.Buffer]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, bufB))
		}
	}
	_, isList := c.(*lib.List[*bytes.Buffer])
	push := d.Push
	push(bufB)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00061() string {
	c := lib.NewContainer[netip.Addr](false)
	d := lib.NewContainer[netip.Addr](true)
	n1 := lib.Fill(c, ipA, ipB)
	n2 := lib.Fill[netip.Addr](d, ipC)
	d.Push(ipA)
	out := ""
	for _, x := range []lib.Container[netip.Addr]{c, d, &ring[netip.Addr]{}} {
		switch v := x.(type) {
		case *lib.Stack[netip.Addr]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[netip.Addr]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, ipB))
		}
	}
	_, isList := c.(*lib.List[netip.Addr])
	push := d.Push
	push(ipB)
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00062() string {
	c := lib.NewContainer[lib.Pair[int, string]](false)
	d := lib.NewContainer[lib.Pair[int, string]](true)
	n1 := lib.Fill(c, lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"})
	n2 := lib.Fill[lib.Pair[int, string]](d, lib.Pair[int, string]{})
	d.Push(lib.Pair[int, string]{3, "x"})
	out := ""
	for _, x := range []lib.Container[lib.Pair[int, string]]{c, d, &ring[lib.Pair[int, string]]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.Pair[int, string]]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.Pair[int, string]]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, lib.Pair[int, string]{1, "y"}))
		}
	}
	_, isList := c.(*lib.List[lib.Pair[int, string]])
	push := d.Push
	push(lib.Pair[int, string]{1, "y"})
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00063() string {
	c := lib.NewContainer[lib.Opt[Pt]](false)
	d := lib.NewContainer[lib.Opt[Pt]](true)
	n1 := lib.Fill(c, lib.Some(Pt{3, 4}), lib.None[Pt]())
	n2 := lib.Fill[lib.Opt[Pt]](d, lib.Some(Pt{}))
	d.Push(lib.Some(Pt{3, 4}))
	out := ""
	for _, x := range []lib.Container[lib.Opt[Pt]]{c, d, &ring[lib.Opt[Pt]]{}} {
		switch v := x.(type) {
		case *lib.Stack[lib.Opt[Pt]]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[lib.Opt[Pt]]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, lib.None[Pt]()))
		}
	}
	_, isList := c.(*lib.List[lib.Opt[Pt]])
	push := d.Push
	push(lib.None[Pt]())
	return fmt.Sprint(n1, n2, out, isList, d.Len())
}

func u00064() string {
	src := lib.From[int](3, 1, 2)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[int] = &ring[int]{vs: []int{2, 3}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(int(3), int(1)), len(drainAll[int]()))
}

func u00065() string {
	src := lib.From[string]("b", "a", "c")
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[string] = &ring[string]{vs: []string{"c", "b"}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(string("b"), string("a")), len(drainAll[string]()))
}

func u00066() string {
	src := lib.From[MyInt](MyInt(3), MyInt(1), MyInt(2))
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[MyInt] = &ring[MyInt]{vs: []MyInt{MyInt(2), MyInt(3)}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(MyInt(MyInt(3)), MyInt(MyInt(1))), len(drainAll[MyInt]()))
}

func u00067() string {
	src := lib.From[Pt](Pt{3, 4}, Pt{1, 2}, Pt{5, 6})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[Pt] = &ring[Pt]{vs: []Pt{Pt{5, 6}, Pt{3, 4}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(Pt(Pt{3, 4}), Pt(Pt{1, 2})), len(drainAll[Pt]()))
}

func u00068() string {
	src := lib.From[Arr](Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[Arr] = &ring[Arr]{vs: []Arr{Arr{n: 3}, Arr{[2]int{3, 4}, 1}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(Arr(Arr{[2]int{3, 4}, 1}), Arr(Arr{[2]int{1, 2}, 2})), len(drainAll[Arr]()))
}

func u00069() string {
	src := lib.From[*Pt](pa, pb, pc)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[*Pt] = &ring[*Pt]{vs: []*Pt{pc, pa}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll((*Pt)(pa), (*Pt)(pb)), len(drainAll[*Pt]()))
}

func u00070() string {
	src := lib.From[Op](opA, opB, opC)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[Op] = &ring[Op]{vs: []Op{opC, opA}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(Op(opA), Op(opB)), len(drainAll[Op]()))
}

func u00071() string {
	src := lib.From[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[Own] = &ring[Own]{vs: []Own{Own{Rank: 2}, Own{lib.Base{Name: "a"}, 3}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(Own(Own{lib.Base{Name: "a"}, 3}), Own(Own{lib.Base{Name: "b"}, 1})), len(drainAll[Own]()))
}

func u00072() string {
	src := lib.From[*Own](oa, ob, oc)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[*Own] = &ring[*Own]{vs: []*Own{oc, oa}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll((*Own)(oa), (*Own)(ob)), len(drainAll[*Own]()))
}

func u00073() string {
	src := lib.From[lib.ID](lib.ID(3), lib.ID(11), lib.ID(2))
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.ID] = &ring[lib.ID]{vs: []lib.ID{lib.ID(2), lib.ID(3)}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.ID(lib.ID(3)), lib.ID(lib.ID(11))), len(drainAll[lib.ID]()))
}

func u00074() string {
	src := lib.From[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.Point] = &ring[lib.Point]{vs: []lib.Point{lib.Point{}, lib.Point{3, 4}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.Point(lib.Point{3, 4}), lib.Point(lib.Point{1, 2})), len(drainAll[lib.Point]()))
}

func u00075() string {
	src := lib.From[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.Grid] = &ring[lib.Grid]{vs: []lib.Grid{lib.Grid{N: 3}, lib.Grid{Cells: [2]int{3, 4}, N: 1}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Grid(lib.Grid{Cells: [2]int{1, 2}})), len(drainAll[lib.Grid]()))
}

func u00076() string {
	src := lib.From[*lib.Base](ba, bb, bc)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[*lib.Base] = &ring[*lib.Base]{vs: []*lib.Base{bc, ba}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll((*lib.Base)(ba), (*lib.Base)(bb)), len(drainAll[*lib.Base]()))
}

func u00077() string {
	src := lib.From[lib.Handler](hA, hB, hC)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.Handler] = &ring[lib.Handler]{vs: []lib.Handler{hC, hA}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.Handler(hA), lib.Handler(hB)), len(drainAll[lib.Handler]()))
}

func u00078() string {
	src := lib.From[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[mid.Rec] = &ring[mid.Rec]{vs: []mid.Rec{mid.Rec{Base: lib.Base{Name: "t"}}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), mid.Rec(mid.Rec{Code: 1})), len(drainAll[mid.Rec]()))
}

func u00079() string {
	src := lib.From[mid.Level](mid.Level(3), mid.Level(1), mid.Level(2))
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[mid.Level] = &ring[mid.Level]{vs: []mid.Level{mid.Level(2), mid.Level(3)}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(mid.Level(mid.Level(3)), mid.Level(mid.Level(1))), len(drainAll[mid.Level]()))
}

func u00080() string {
	src := lib.From[time.Duration](3 * time.Second, time.Millisecond, 2 * time.Minute)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[time.Duration] = &ring[time.Duration]{vs: []time.Duration{2 * time.Minute, 3 * time.Second}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(time.Duration(3 * time.Second), time.Duration(time.Millisecond)), len(drainAll[time.Duration]()))
}

func u00081() string {
	src := lib.From[*bytes.Buffer](bufA, bufB, bufC)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[*bytes.Buffer] = &ring[*bytes.Buffer]{vs: []*bytes.Buffer{bufC, bufA}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll((*bytes.Buffer)(bufA), (*bytes.Buffer)(bufB)), len(drainAll[*bytes.Buffer]()))
}

func u00082() string {
	src := lib.From[netip.Addr](ipA, ipB, ipC)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[netip.Addr] = &ring[netip.Addr]{vs: []netip.Addr{ipC, ipA}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(netip.Addr(ipA), netip.Addr(ipB)), len(drainAll[netip.Addr]()))
}

func u00083() string {
	src := lib.From[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{})
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.Pair[int, string]] = &ring[lib.Pair[int, string]]{vs: []lib.Pair[int, string]{lib.Pair[int, string]{}, lib.Pair[int, string]{3, "x"}}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), lib.Pair[int, string](lib.Pair[int, string]{1, "y"})), len(drainAll[lib.Pair[int, string]]()))
}

func u00084() string {
	src := lib.From[lib.Opt[Pt]](lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{}))
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[lib.Opt[Pt]] = &ring[lib.Opt[Pt]]{vs: []lib.Opt[Pt]{lib.Some(Pt{}), lib.Some(Pt{3, 4})}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll(lib.Opt[Pt](lib.Some(Pt{3, 4})), lib.Opt[Pt](lib.None[Pt]())), len(drainAll[lib.Opt[Pt]]()))
}

func u00085() string {
	xs := []int{3, 1, 2}
	other := int(1)
	swap := func(int) int { return other }
	ss := lib.Map(xs, func(v int) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[int])
	n := lib.Reduce(xs, 0, func(n int, v int) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v int) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v int) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[int](3), lib.Apply(int(3), swap), lib.Apply(int(2), swap, lib.Ident[int]), f(2), lib.Repeat[int](2, 2), strs(xs...), len(strs[int]()))
}

func u00086() string {
	xs := []string{"b", "a", "c"}
	other := string("a")
	swap := func(string) string { return other }
	ss := lib.Map(xs, func(v string) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[string])
	n := lib.Reduce(xs, 0, func(n int, v string) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v string) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v string) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[string]("b"), lib.Apply(string("b"), swap), lib.Apply(string("c"), swap, lib.Ident[string]), f("c"), lib.Repeat[string]("c", 2), strs(xs...), len(strs[string]()))
}

func u00087() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	other := MyInt(MyInt(1))
	swap := func(MyInt) MyInt { return other }
	ss := lib.Map(xs, func(v MyInt) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[MyInt])
	n := lib.Reduce(xs, 0, func(n int, v MyInt) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v MyInt) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v MyInt) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[MyInt](MyInt(3)), lib.Apply(MyInt(MyInt(3)), swap), lib.Apply(MyInt(MyInt(2)), swap, lib.Ident[MyInt]), f(MyInt(2)), lib.Repeat[MyInt](MyInt(2), 2), strs(xs...), len(strs[MyInt]()))
}

func u00088() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}
	other := Pt(Pt{1, 2})
	swap := func(Pt) Pt { return other }
	ss := lib.Map(xs, func(v Pt) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[Pt])
	n := lib.Reduce(xs, 0, func(n int, v Pt) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v Pt) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v Pt) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[Pt](Pt{3, 4}), lib.Apply(Pt(Pt{3, 4}), swap), lib.Apply(Pt(Pt{5, 6}), swap, lib.Ident[Pt]), f(Pt{5, 6}), lib.Repeat[Pt](Pt{5, 6}, 2), strs(xs...), len(strs[Pt]()))
}

func u00089() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}}
	other := Arr(Arr{[2]int{1, 2}, 2})
	swap := func(Arr) Arr { return other }
	ss := lib.Map(xs, func(v Arr) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[Arr])
	n := lib.Reduce(xs, 0, func(n int, v Arr) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v Arr) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v Arr) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[Arr](Arr{[2]int{3, 4}, 1}), lib.Apply(Arr(Arr{[2]int{3, 4}, 1}), swap), lib.Apply(Arr(Arr{n: 3}), swap, lib.Ident[Arr]), f(Arr{n: 3}), lib.Repeat[Arr](Arr{n: 3}, 2), strs(xs...), len(strs[Arr]()))
}

func u00090() string {
	xs := []*Pt{pa, pb, pc}
	other := (*Pt)(pb)
	swap := func(*Pt) *Pt { return other }
	ss := lib.Map(xs, func(v *Pt) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[*Pt])
	n := lib.Reduce(xs, 0, func(n int, v *Pt) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v *Pt) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v *Pt) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[*Pt](pa), lib.Apply((*Pt)(pa), swap), lib.Apply((*Pt)(pc), swap, lib.Ident[*Pt]), f(pc), lib.Repeat[*Pt](pc, 2), strs(xs...), len(strs[*Pt]()))
}

func u00091() string {
	xs := []Op{opA, opB, opC}
	other := Op(opB)
	swap := func(Op) Op { return other }
	ss := lib.Map(xs, func(v Op) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[Op])
	n := lib.Reduce(xs, 0, func(n int, v Op) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v Op) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v Op) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[Op](opA), lib.Apply(Op(opA), swap), lib.Apply(Op(opC), swap, lib.Ident[Op]), f(opC), lib.Repeat[Op](opC, 2), strs(xs...), len(strs[Op]()))
}

func u00092() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}}
	other := Own(Own{lib.Base{Name: "b"}, 1})
	swap := func(Own) Own { return other }
	ss := lib.Map(xs, func(v Own) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[Own])
	n := lib.Reduce(xs, 0, func(n int, v Own) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v Own) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v Own) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[Own](Own{lib.Base{Name: "a"}, 3}), lib.Apply(Own(Own{lib.Base{Name: "a"}, 3}), swap), lib.Apply(Own(Own{Rank: 2}), swap, lib.Ident[Own]), f(Own{Rank: 2}), lib.Repeat[Own](Own{Rank: 2}, 2), strs(xs...), len(strs[Own]()))
}

func u00093() string {
	xs := []*Own{oa, ob, oc}
	other := (*Own)(ob)
	swap := func(*Own) *Own { return other }
	ss := lib.Map(xs, func(v *Own) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[*Own])
	n := lib.Reduce(xs, 0, func(n int, v *Own) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v *Own) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v *Own) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[*Own](oa), lib.Apply((*Own)(oa), swap), lib.Apply((*Own)(oc), swap, lib.Ident[*Own]), f(oc), lib.Repeat[*Own](oc, 2), strs(xs...), len(strs[*Own]()))
}

func u00094() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	other := lib.ID(lib.ID(11))
	swap := func(lib.ID) lib.ID { return other }
	ss := lib.Map(xs, func(v lib.ID) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.ID])
	n := lib.Reduce(xs, 0, func(n int, v lib.ID) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.ID) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.ID) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.ID](lib.ID(3)), lib.Apply(lib.ID(lib.ID(3)), swap), lib.Apply(lib.ID(lib.ID(2)), swap, lib.Ident[lib.ID]), f(lib.ID(2)), lib.Repeat[lib.ID](lib.ID(2), 2), strs(xs...), len(strs[lib.ID]()))
}

func u00095() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}}
	other := lib.Point(lib.Point{1, 2})
	swap := func(lib.Point) lib.Point { return other }
	ss := lib.Map(xs, func(v lib.Point) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.Point])
	n := lib.Reduce(xs, 0, func(n int, v lib.Point) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.Point) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.Point) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.Point](lib.Point{3, 4}), lib.Apply(lib.Point(lib.Point{3, 4}), swap), lib.Apply(lib.Point(lib.Point{}), swap, lib.Ident[lib.Point]), f(lib.Point{}), lib.Repeat[lib.Point](lib.Point{}, 2), strs(xs...), len(strs[lib.Point]()))
}

func u00096() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}}
	other := lib.Grid(lib.Grid{Cells: [2]int{1, 2}})
	swap := func(lib.Grid) lib.Grid { return other }
	ss := lib.Map(xs, func(v lib.Grid) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.Grid])
	n := lib.Reduce(xs, 0, func(n int, v lib.Grid) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.Grid) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.Grid) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Apply(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), swap), lib.Apply(lib.Grid(lib.Grid{N: 3}), swap, lib.Ident[lib.Grid]), f(lib.Grid{N: 3}), lib.Repeat[lib.Grid](lib.Grid{N: 3}, 2), strs(xs...), len(strs[lib.Grid]()))
}

func u00097() string {
	xs := []*lib.Base{ba, bb, bc}
	other := (*lib.Base)(bb)
	swap := func(*lib.Base) *lib.Base { return other }
	ss := lib.Map(xs, func(v *lib.Base) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[*lib.Base])
	n := lib.Reduce(xs, 0, func(n int, v *lib.Base) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v *lib.Base) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v *lib.Base) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[*lib.Base](ba), lib.Apply((*lib.Base)(ba), swap), lib.Apply((*lib.Base)(bc), swap, lib.Ident[*lib.Base]), f(bc), lib.Repeat[*lib.Base](bc, 2), strs(xs...), len(strs[*lib.Base]()))
}

func u00098() string {
	xs := []lib.Handler{hA, hB, hC}
	other := lib.Handler(hB)
	swap := func(lib.Handler) lib.Handler { return other }
	ss := lib.Map(xs, func(v lib.Handler) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.Handler])
	n := lib.Reduce(xs, 0, func(n int, v lib.Handler) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.Handler) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.Handler) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.Handler](hA), lib.Apply(lib.Handler(hA), swap), lib.Apply(lib.Handler(hC), swap, lib.Ident[lib.Handler]), f(hC), lib.Repeat[lib.Handler](hC, 2), strs(xs...), len(strs[lib.Handler]()))
}

func u00099() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}}
	other := mid.Rec(mid.Rec{Code: 1})
	swap := func(mid.Rec) mid.Rec { return other }
	ss := lib.Map(xs, func(v mid.Rec) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[mid.Rec])
	n := lib.Reduce(xs, 0, func(n int, v mid.Rec) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v mid.Rec) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v mid.Rec) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.Apply(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), swap), lib.Apply(mid.Rec(mid.Rec{Base: lib.Base{Name: "t"}}), swap, lib.Ident[mid.Rec]), f(mid.Rec{Base: lib.Base{Name: "t"}}), lib.Repeat[mid.Rec](mid.Rec{Base: lib.Base{Name: "t"}}, 2), strs(xs...), len(strs[mid.Rec]()))
}

func u00100() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	other := mid.Level(mid.Level(1))
	swap := func(mid.Level) mid.Level { return other }
	ss := lib.Map(xs, func(v mid.Level) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[mid.Level])
	n := lib.Reduce(xs, 0, func(n int, v mid.Level) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v mid.Level) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v mid.Level) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[mid.Level](mid.Level(3)), lib.Apply(mid.Level(mid.Level(3)), swap), lib.Apply(mid.Level(mid.Level(2)), swap, lib.Ident[mid.Level]), f(mid.Level(2)), lib.Repeat[mid.Level](mid.Level(2), 2), strs(xs...), len(strs[mid.Level]()))
}

func u00101() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	other := time.Duration(time.Millisecond)
	swap := func(time.Duration) time.Duration { return other }
	ss := lib.Map(xs, func(v time.Duration) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[time.Duration])
	n := lib.Reduce(xs, 0, func(n int, v time.Duration) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v time.Duration) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v time.Duration) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[time.Duration](3 * time.Second), lib.Apply(time.Duration(3 * time.Second), swap), lib.Apply(time.Duration(2 * time.Minute), swap, lib.Ident[time.Duration]), f(2 * time.Minute), lib.Repeat[time.Duration](2 * time.Minute, 2), strs(xs...), len(strs[time.Duration]()))
}

func u00102() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC}
	other := (*bytes.Buffer)(bufB)
	swap := func(*bytes.Buffer) *bytes.Buffer { return other }
	ss := lib.Map(xs, func(v *bytes.Buffer) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[*bytes.Buffer])
	n := lib.Reduce(xs, 0, func(n int, v *bytes.Buffer) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v *bytes.Buffer) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v *bytes.Buffer) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[*bytes.Buffer](bufA), lib.Apply((*bytes.Buffer)(bufA), swap), lib.Apply((*bytes.Buffer)(bufC), swap, lib.Ident[*bytes.Buffer]), f(bufC), lib.Repeat[*bytes.Buffer](bufC, 2), strs(xs...), len(strs[*bytes.Buffer]()))
}

func u00103() string {
	xs := []netip.Addr{ipA, ipB, ipC}
	other := netip.Addr(ipB)
	swap := func(netip.Addr) netip.Addr { return other }
	ss := lib.Map(xs, func(v netip.Addr) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[netip.Addr])
	n := lib.Reduce(xs, 0, func(n int, v netip.Addr) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v netip.Addr) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v netip.Addr) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[netip.Addr](ipA), lib.Apply(netip.Addr(ipA), swap), lib.Apply(netip.Addr(ipC), swap, lib.Ident[netip.Addr]), f(ipC), lib.Repeat[netip.Addr](ipC, 2), strs(xs...), len(strs[netip.Addr]()))
}

func u00104() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}}
	other := lib.Pair[int, string](lib.Pair[int, string]{1, "y"})
	swap := func(lib.Pair[int, string]) lib.Pair[int, string] { return other }
	ss := lib.Map(xs, func(v lib.Pair[int, string]) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.Pair[int, string]])
	n := lib.Reduce(xs, 0, func(n int, v lib.Pair[int, string]) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.Pair[int, string]) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.Pair[int, string]) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), lib.Apply(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), swap), lib.Apply(lib.Pair[int, string](lib.Pair[int, string]{}), swap, lib.Ident[lib.Pair[int, string]]), f(lib.Pair[int, string]{}), lib.Repeat[lib.Pair[int, string]](lib.Pair[int, string]{}, 2), strs(xs...), len(strs[lib.Pair[int, string]]()))
}

func u00105() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{})}
	other := lib.Opt[Pt](lib.None[Pt]())
	swap := func(lib.Opt[Pt]) lib.Opt[Pt] { return other }
	ss := lib.Map(xs, func(v lib.Opt[Pt]) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[lib.Opt[Pt]])
	n := lib.Reduce(xs, 0, func(n int, v lib.Opt[Pt]) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v lib.Opt[Pt]) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v lib.Opt[Pt]) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[lib.Opt[Pt]](lib.Some(Pt{3, 4})), lib.Apply(lib.Opt[Pt](lib.Some(Pt{3, 4})), swap), lib.Apply(lib.Opt[Pt](lib.Some(Pt{})), swap, lib.Ident[lib.Opt[Pt]]), f(lib.Some(Pt{})), lib.Repeat[lib.Opt[Pt]](lib.Some(Pt{}), 2), strs(xs...), len(strs[lib.Opt[Pt]]()))
}

func u00106() string {
	s, n := lib.Some[int](3), lib.None[int]()
	other := int(2)
	f := func(int) int { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(int(3), int(1))
	return fmt.Sprint(s.OrElse(1), n.OrElse(1), s.Then(f).OrElse(1), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(2), lastOf[int]().IsSome())
}

func u00107() string {
	s, n := lib.Some[string]("b"), lib.None[string]()
	other := string("c")
	f := func(string) string { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(string("b"), string("a"))
	return fmt.Sprint(s.OrElse("a"), n.OrElse("a"), s.Then(f).OrElse("a"), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse("c"), lastOf[string]().IsSome())
}

func u00108() string {
	s, n := lib.Some[MyInt](MyInt(3)), lib.None[MyInt]()
	other := MyInt(MyInt(2))
	f := func(MyInt) MyInt { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(MyInt(MyInt(3)), MyInt(MyInt(1)))
	return fmt.Sprint(s.OrElse(MyInt(1)), n.OrElse(MyInt(1)), s.Then(f).OrElse(MyInt(1)), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(MyInt(2)), lastOf[MyInt]().IsSome())
}

func u00109() string {
	s, n := lib.Some[Pt](Pt{3, 4}), lib.None[Pt]()
	other := Pt(Pt{5, 6})
	f := func(Pt) Pt { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(Pt(Pt{3, 4}), Pt(Pt{1, 2}))
	return fmt.Sprint(s.OrElse(Pt{1, 2}), n.OrElse(Pt{1, 2}), s.Then(f).OrElse(Pt{1, 2}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(Pt{5, 6}), lastOf[Pt]().IsSome())
}

func u00110() string {
	s, n := lib.Some[Arr](Arr{[2]int{3, 4}, 1}), lib.None[Arr]()
	other := Arr(Arr{n: 3})
	f := func(Arr) Arr { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(Arr(Arr{[2]int{3, 4}, 1}), Arr(Arr{[2]int{1, 2}, 2}))
	return fmt.Sprint(s.OrElse(Arr{[2]int{1, 2}, 2}), n.OrElse(Arr{[2]int{1, 2}, 2}), s.Then(f).OrElse(Arr{[2]int{1, 2}, 2}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(Arr{n: 3}), lastOf[Arr]().IsSome())
}

func u00111() string {
	s, n := lib.Some[*Pt](pa), lib.None[*Pt]()
	other := (*Pt)(pc)
	f := func(*Pt) *Pt { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf((*Pt)(pa), (*Pt)(pb))
	return fmt.Sprint(s.OrElse(pb), n.OrElse(pb), s.Then(f).OrElse(pb), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(pc), lastOf[*Pt]().IsSome())
}

func u00112() string {
	s, n := lib.Some[Op](opA), lib.None[Op]()
	other := Op(opC)
	f := func(Op) Op { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(Op(opA), Op(opB))
	return fmt.Sprint(s.OrElse(opB), n.OrElse(opB), s.Then(f).OrElse(opB), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(opC), lastOf[Op]().IsSome())
}

func u00113() string {
	s, n := lib.Some[Own](Own{lib.Base{Name: "a"}, 3}), lib.None[Own]()
	other := Own(Own{Rank: 2})
	f := func(Own) Own { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(Own(Own{lib.Base{Name: "a"}, 3}), Own(Own{lib.Base{Name: "b"}, 1}))
	return fmt.Sprint(s.OrElse(Own{lib.Base{Name: "b"}, 1}), n.OrElse(Own{lib.Base{Name: "b"}, 1}), s.Then(f).OrElse(Own{lib.Base{Name: "b"}, 1}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(Own{Rank: 2}), lastOf[Own]().IsSome())
}

func u00114() string {
	s, n := lib.Some[*Own](oa), lib.None[*Own]()
	other := (*Own)(oc)
	f := func(*Own) *Own { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf((*Own)(oa), (*Own)(ob))
	return fmt.Sprint(s.OrElse(ob), n.OrElse(ob), s.Then(f).OrElse(ob), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(oc), lastOf[*Own]().IsSome())
}

func u00115() string {
	s, n := lib.Some[lib.ID](lib.ID(3)), lib.None[lib.ID]()
	other := lib.ID(lib.ID(2))
	f := func(lib.ID) lib.ID { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.ID(lib.ID(3)), lib.ID(lib.ID(11)))
	return fmt.Sprint(s.OrElse(lib.ID(11)), n.OrElse(lib.ID(11)), s.Then(f).OrElse(lib.ID(11)), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(lib.ID(2)), lastOf[lib.ID]().IsSome())
}

func u00116() string {
	s, n := lib.Some[lib.Point](lib.Point{3, 4}), lib.None[lib.Point]()
	other := lib.Point(lib.Point{})
	f := func(lib.Point) lib.Point { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.Point(lib.Point{3, 4}), lib.Point(lib.Point{1, 2}))
	return fmt.Sprint(s.OrElse(lib.Point{1, 2}), n.OrElse(lib.Point{1, 2}), s.Then(f).OrElse(lib.Point{1, 2}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(lib.Point{}), lastOf[lib.Point]().IsSome())
}

func u00117() string {
	s, n := lib.Some[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.None[lib.Grid]()
	other := lib.Grid(lib.Grid{N: 3})
	f := func(lib.Grid) lib.Grid { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Grid(lib.Grid{Cells: [2]int{1, 2}}))
	return fmt.Sprint(s.OrElse(lib.Grid{Cells: [2]int{1, 2}}), n.OrElse(lib.Grid{Cells: [2]int{1, 2}}), s.Then(f).OrElse(lib.Grid{Cells: [2]int{1, 2}}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(lib.Grid{N: 3}), lastOf[lib.Grid]().IsSome())
}

func u00118() string {
	s, n := lib.Some[*lib.Base](ba), lib.None[*lib.Base]()
	other := (*lib.Base)(bc)
	f := func(*lib.Base) *lib.Base { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf((*lib.Base)(ba), (*lib.Base)(bb))
	return fmt.Sprint(s.OrElse(bb), n.OrElse(bb), s.Then(f).OrElse(bb), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(bc), lastOf[*lib.Base]().IsSome())
}

func u00119() string {
	s, n := lib.Some[lib.Handler](hA), lib.None[lib.Handler]()
	other := lib.Handler(hC)
	f := func(lib.Handler) lib.Handler { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.Handler(hA), lib.Handler(hB))
	return fmt.Sprint(s.OrElse(hB), n.OrElse(hB), s.Then(f).OrElse(hB), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(hC), lastOf[lib.Handler]().IsSome())
}

func u00120() string {
	s, n := lib.Some[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.None[mid.Rec]()
	other := mid.Rec(mid.Rec{Base: lib.Base{Name: "t"}})
	f := func(mid.Rec) mid.Rec { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), mid.Rec(mid.Rec{Code: 1}))
	return fmt.Sprint(s.OrElse(mid.Rec{Code: 1}), n.OrElse(mid.Rec{Code: 1}), s.Then(f).OrElse(mid.Rec{Code: 1}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(mid.Rec{Base: lib.Base{Name: "t"}}), lastOf[mid.Rec]().IsSome())
}

func u00121() string {
	s, n := lib.Some[mid.Level](mid.Level(3)), lib.None[mid.Level]()
	other := mid.Level(mid.Level(2))
	f := func(mid.Level) mid.Level { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(mid.Level(mid.Level(3)), mid.Level(mid.Level(1)))
	return fmt.Sprint(s.OrElse(mid.Level(1)), n.OrElse(mid.Level(1)), s.Then(f).OrElse(mid.Level(1)), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(mid.Level(2)), lastOf[mid.Level]().IsSome())
}

func u00122() string {
	s, n := lib.Some[time.Duration](3 * time.Second), lib.None[time.Duration]()
	other := time.Duration(2 * time.Minute)
	f := func(time.Duration) time.Duration { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(time.Duration(3 * time.Second), time.Duration(time.Millisecond))
	return fmt.Sprint(s.OrElse(time.Millisecond), n.OrElse(time.Millisecond), s.Then(f).OrElse(time.Millisecond), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(2 * time.Minute), lastOf[time.Duration]().IsSome())
}

func u00123() string {
	s, n := lib.Some[*bytes.Buffer](bufA), lib.None[*bytes.Buffer]()
	other := (*bytes.Buffer)(bufC)
	f := func(*bytes.Buffer) *bytes.Buffer { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf((*bytes.Buffer)(bufA), (*bytes.Buffer)(bufB))
	return fmt.Sprint(s.OrElse(bufB), n.OrElse(bufB), s.Then(f).OrElse(bufB), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(bufC), lastOf[*bytes.Buffer]().IsSome())
}

func u00124() string {
	s, n := lib.Some[netip.Addr](ipA), lib.None[netip.Addr]()
	other := netip.Addr(ipC)
	f := func(netip.Addr) netip.Addr { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(netip.Addr(ipA), netip.Addr(ipB))
	return fmt.Sprint(s.OrElse(ipB), n.OrElse(ipB), s.Then(f).OrElse(ipB), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(ipC), lastOf[netip.Addr]().IsSome())
}

func u00125() string {
	s, n := lib.Some[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), lib.None[lib.Pair[int, string]]()
	other := lib.Pair[int, string](lib.Pair[int, string]{})
	f := func(lib.Pair[int, string]) lib.Pair[int, string] { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), lib.Pair[int, string](lib.Pair[int, string]{1, "y"}))
	return fmt.Sprint(s.OrElse(lib.Pair[int, string]{1, "y"}), n.OrElse(lib.Pair[int, string]{1, "y"}), s.Then(f).OrElse(lib.Pair[int, string]{1, "y"}), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(lib.Pair[int, string]{}), lastOf[lib.Pair[int, string]]().IsSome())
}

func u00126() string {
	s, n := lib.Some[lib.Opt[Pt]](lib.Some(Pt{3, 4})), lib.None[lib.Opt[Pt]]()
	other := lib.Opt[Pt](lib.Some(Pt{}))
	f := func(lib.Opt[Pt]) lib.Opt[Pt] { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf(lib.Opt[Pt](lib.Some(Pt{3, 4})), lib.Opt[Pt](lib.None[Pt]()))
	return fmt.Sprint(s.OrElse(lib.None[Pt]()), n.OrElse(lib.None[Pt]()), s.Then(f).OrElse(lib.None[Pt]()), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse(lib.Some(Pt{})), lastOf[lib.Opt[Pt]]().IsSome())
}

func u00127() string {
	p := lib.PairOf[int, int](3, 7)
	q := p.Swap()
	p.SetFirst(1)
	pp := &p
	pp.SetFirst(2)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[int](3)
	var asPair lib.Pair[int, int] = tw
	zs := lib.Zip([]int{3, 1}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", int(3), int(1))[1].Second)
}

func u00128() string {
	p := lib.PairOf[string, int]("b", 7)
	q := p.Swap()
	p.SetFirst("a")
	pp := &p
	pp.SetFirst("c")
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[string]("b")
	var asPair lib.Pair[string, string] = tw
	zs := lib.Zip([]string{"b", "a"}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", string("b"), string("a"))[1].Second)
}

func u00129() string {
	p := lib.PairOf[MyInt, int](MyInt(3), 7)
	q := p.Swap()
	p.SetFirst(MyInt(1))
	pp := &p
	pp.SetFirst(MyInt(2))
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[MyInt](MyInt(3))
	var asPair lib.Pair[MyInt, MyInt] = tw
	zs := lib.Zip([]MyInt{MyInt(3), MyInt(1)}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", MyInt(MyInt(3)), MyInt(MyInt(1)))[1].Second)
}

func u00130() string {
	p := lib.PairOf[Pt, int](Pt{3, 4}, 7)
	q := p.Swap()
	p.SetFirst(Pt{1, 2})
	pp := &p
	pp.SetFirst(Pt{5, 6})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[Pt](Pt{3, 4})
	var asPair lib.Pair[Pt, Pt] = tw
	zs := lib.Zip([]Pt{Pt{3, 4}, Pt{1, 2}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", Pt(Pt{3, 4}), Pt(Pt{1, 2}))[1].Second)
}

func u00131() string {
	p := lib.PairOf[Arr, int](Arr{[2]int{3, 4}, 1}, 7)
	q := p.Swap()
	p.SetFirst(Arr{[2]int{1, 2}, 2})
	pp := &p
	pp.SetFirst(Arr{n: 3})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[Arr](Arr{[2]int{3, 4}, 1})
	var asPair lib.Pair[Arr, Arr] = tw
	zs := lib.Zip([]Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", Arr(Arr{[2]int{3, 4}, 1}), Arr(Arr{[2]int{1, 2}, 2}))[1].Second)
}

func u00132() string {
	p := lib.PairOf[*Pt, int](pa, 7)
	q := p.Swap()
	p.SetFirst(pb)
	pp := &p
	pp.SetFirst(pc)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[*Pt](pa)
	var asPair lib.Pair[*Pt, *Pt] = tw
	zs := lib.Zip([]*Pt{pa, pb}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", (*Pt)(pa), (*Pt)(pb))[1].Second)
}

func u00133() string {
	p := lib.PairOf[Op, int](opA, 7)
	q := p.Swap()
	p.SetFirst(opB)
	pp := &p
	pp.SetFirst(opC)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[Op](opA)
	var asPair lib.Pair[Op, Op] = tw
	zs := lib.Zip([]Op{opA, opB}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", Op(opA), Op(opB))[1].Second)
}

func u00134() string {
	p := lib.PairOf[Own, int](Own{lib.Base{Name: "a"}, 3}, 7)
	q := p.Swap()
	p.SetFirst(Own{lib.Base{Name: "b"}, 1})
	pp := &p
	pp.SetFirst(Own{Rank: 2})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[Own](Own{lib.Base{Name: "a"}, 3})
	var asPair lib.Pair[Own, Own] = tw
	zs := lib.Zip([]Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", Own(Own{lib.Base{Name: "a"}, 3}), Own(Own{lib.Base{Name: "b"}, 1}))[1].Second)
}

func u00135() string {
	p := lib.PairOf[*Own, int](oa, 7)
	q := p.Swap()
	p.SetFirst(ob)
	pp := &p
	pp.SetFirst(oc)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[*Own](oa)
	var asPair lib.Pair[*Own, *Own] = tw
	zs := lib.Zip([]*Own{oa, ob}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", (*Own)(oa), (*Own)(ob))[1].Second)
}

func u00136() string {
	p := lib.PairOf[lib.ID, int](lib.ID(3), 7)
	q := p.Swap()
	p.SetFirst(lib.ID(11))
	pp := &p
	pp.SetFirst(lib.ID(2))
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.ID](lib.ID(3))
	var asPair lib.Pair[lib.ID, lib.ID] = tw
	zs := lib.Zip([]lib.ID{lib.ID(3), lib.ID(11)}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.ID(lib.ID(3)), lib.ID(lib.ID(11)))[1].Second)
}

func u00137() string {
	p := lib.PairOf[lib.Point, int](lib.Point{3, 4}, 7)
	q := p.Swap()
	p.SetFirst(lib.Point{1, 2})
	pp := &p
	pp.SetFirst(lib.Point{})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.Point](lib.Point{3, 4})
	var asPair lib.Pair[lib.Point, lib.Point] = tw
	zs := lib.Zip([]lib.Point{lib.Point{3, 4}, lib.Point{1, 2}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.Point(lib.Point{3, 4}), lib.Point(lib.Point{1, 2}))[1].Second)
}

func u00138() string {
	p := lib.PairOf[lib.Grid, int](lib.Grid{Cells: [2]int{3, 4}, N: 1}, 7)
	q := p.Swap()
	p.SetFirst(lib.Grid{Cells: [2]int{1, 2}})
	pp := &p
	pp.SetFirst(lib.Grid{N: 3})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1})
	var asPair lib.Pair[lib.Grid, lib.Grid] = tw
	zs := lib.Zip([]lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Grid(lib.Grid{Cells: [2]int{1, 2}}))[1].Second)
}

func u00139() string {
	p := lib.PairOf[*lib.Base, int](ba, 7)
	q := p.Swap()
	p.SetFirst(bb)
	pp := &p
	pp.SetFirst(bc)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[*lib.Base](ba)
	var asPair lib.Pair[*lib.Base, *lib.Base] = tw
	zs := lib.Zip([]*lib.Base{ba, bb}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", (*lib.Base)(ba), (*lib.Base)(bb))[1].Second)
}

func u00140() string {
	p := lib.PairOf[lib.Handler, int](hA, 7)
	q := p.Swap()
	p.SetFirst(hB)
	pp := &p
	pp.SetFirst(hC)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.Handler](hA)
	var asPair lib.Pair[lib.Handler, lib.Handler] = tw
	zs := lib.Zip([]lib.Handler{hA, hB}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.Handler(hA), lib.Handler(hB))[1].Second)
}

func u00141() string {
	p := lib.PairOf[mid.Rec, int](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, 7)
	q := p.Swap()
	p.SetFirst(mid.Rec{Code: 1})
	pp := &p
	pp.SetFirst(mid.Rec{Base: lib.Base{Name: "t"}})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	var asPair lib.Pair[mid.Rec, mid.Rec] = tw
	zs := lib.Zip([]mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), mid.Rec(mid.Rec{Code: 1}))[1].Second)
}

func u00142() string {
	p := lib.PairOf[mid.Level, int](mid.Level(3), 7)
	q := p.Swap()
	p.SetFirst(mid.Level(1))
	pp := &p
	pp.SetFirst(mid.Level(2))
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[mid.Level](mid.Level(3))
	var asPair lib.Pair[mid.Level, mid.Level] = tw
	zs := lib.Zip([]mid.Level{mid.Level(3), mid.Level(1)}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", mid.Level(mid.Level(3)), mid.Level(mid.Level(1)))[1].Second)
}

func u00143() string {
	p := lib.PairOf[time.Duration, int](3 * time.Second, 7)
	q := p.Swap()
	p.SetFirst(time.Millisecond)
	pp := &p
	pp.SetFirst(2 * time.Minute)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[time.Duration](3 * time.Second)
	var asPair lib.Pair[time.Duration, time.Duration] = tw
	zs := lib.Zip([]time.Duration{3 * time.Second, time.Millisecond}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", time.Duration(3 * time.Second), time.Duration(time.Millisecond))[1].Second)
}

func u00144() string {
	p := lib.PairOf[*bytes.Buffer, int](bufA, 7)
	q := p.Swap()
	p.SetFirst(bufB)
	pp := &p
	pp.SetFirst(bufC)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[*bytes.Buffer](bufA)
	var asPair lib.Pair[*bytes.Buffer, *bytes.Buffer] = tw
	zs := lib.Zip([]*bytes.Buffer{bufA, bufB}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", (*bytes.Buffer)(bufA), (*bytes.Buffer)(bufB))[1].Second)
}

func u00145() string {
	p := lib.PairOf[netip.Addr, int](ipA, 7)
	q := p.Swap()
	p.SetFirst(ipB)
	pp := &p
	pp.SetFirst(ipC)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[netip.Addr](ipA)
	var asPair lib.Pair[netip.Addr, netip.Addr] = tw
	zs := lib.Zip([]netip.Addr{ipA, ipB}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", netip.Addr(ipA), netip.Addr(ipB))[1].Second)
}

func u00146() string {
	p := lib.PairOf[lib.Pair[int, string], int](lib.Pair[int, string]{3, "x"}, 7)
	q := p.Swap()
	p.SetFirst(lib.Pair[int, string]{1, "y"})
	pp := &p
	pp.SetFirst(lib.Pair[int, string]{})
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"})
	var asPair lib.Pair[lib.Pair[int, string], lib.Pair[int, string]] = tw
	zs := lib.Zip([]lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), lib.Pair[int, string](lib.Pair[int, string]{1, "y"}))[1].Second)
}

func u00147() string {
	p := lib.PairOf[lib.Opt[Pt], int](lib.Some(Pt{3, 4}), 7)
	q := p.Swap()
	p.SetFirst(lib.None[Pt]())
	pp := &p
	pp.SetFirst(lib.Some(Pt{}))
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[lib.Opt[Pt]](lib.Some(Pt{3, 4}))
	var asPair lib.Pair[lib.Opt[Pt], lib.Opt[Pt]] = tw
	zs := lib.Zip([]lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt]()}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", lib.Opt[Pt](lib.Some(Pt{3, 4})), lib.Opt[Pt](lib.None[Pt]()))[1].Second)
}

func u00148() string {
	t := lib.NewTable[string, int]()
	t.Put("x", 3)
	t.Put("y", 1)
	t.Put("x", 2)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) int { calls++; return t.Or(k, 1) })
	m("x")
	m("x")
	m("q")
	var vals []int
	t.Each(func(k string, v int) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", 3), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00149() string {
	t := lib.NewTable[string, string]()
	t.Put("x", "b")
	t.Put("y", "a")
	t.Put("x", "c")
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) string { calls++; return t.Or(k, "a") })
	m("x")
	m("x")
	m("q")
	var vals []string
	t.Each(func(k string, v string) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", "b"), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00150() string {
	t := lib.NewTable[string, MyInt]()
	t.Put("x", MyInt(3))
	t.Put("y", MyInt(1))
	t.Put("x", MyInt(2))
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) MyInt { calls++; return t.Or(k, MyInt(1)) })
	m("x")
	m("x")
	m("q")
	var vals []MyInt
	t.Each(func(k string, v MyInt) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", MyInt(3)), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00151() string {
	t := lib.NewTable[string, Pt]()
	t.Put("x", Pt{3, 4})
	t.Put("y", Pt{1, 2})
	t.Put("x", Pt{5, 6})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) Pt { calls++; return t.Or(k, Pt{1, 2}) })
	m("x")
	m("x")
	m("q")
	var vals []Pt
	t.Each(func(k string, v Pt) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", Pt{3, 4}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00152() string {
	t := lib.NewTable[string, Arr]()
	t.Put("x", Arr{[2]int{3, 4}, 1})
	t.Put("y", Arr{[2]int{1, 2}, 2})
	t.Put("x", Arr{n: 3})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) Arr { calls++; return t.Or(k, Arr{[2]int{1, 2}, 2}) })
	m("x")
	m("x")
	m("q")
	var vals []Arr
	t.Each(func(k string, v Arr) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", Arr{[2]int{3, 4}, 1}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00153() string {
	t := lib.NewTable[string, *Pt]()
	t.Put("x", pa)
	t.Put("y", pb)
	t.Put("x", pc)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) *Pt { calls++; return t.Or(k, pb) })
	m("x")
	m("x")
	m("q")
	var vals []*Pt
	t.Each(func(k string, v *Pt) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", pa), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00154() string {
	t := lib.NewTable[string, Op]()
	t.Put("x", opA)
	t.Put("y", opB)
	t.Put("x", opC)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) Op { calls++; return t.Or(k, opB) })
	m("x")
	m("x")
	m("q")
	var vals []Op
	t.Each(func(k string, v Op) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", opA), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00155() string {
	t := lib.NewTable[string, Own]()
	t.Put("x", Own{lib.Base{Name: "a"}, 3})
	t.Put("y", Own{lib.Base{Name: "b"}, 1})
	t.Put("x", Own{Rank: 2})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) Own { calls++; return t.Or(k, Own{lib.Base{Name: "b"}, 1}) })
	m("x")
	m("x")
	m("q")
	var vals []Own
	t.Each(func(k string, v Own) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", Own{lib.Base{Name: "a"}, 3}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00156() string {
	t := lib.NewTable[string, *Own]()
	t.Put("x", oa)
	t.Put("y", ob)
	t.Put("x", oc)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) *Own { calls++; return t.Or(k, ob) })
	m("x")
	m("x")
	m("q")
	var vals []*Own
	t.Each(func(k string, v *Own) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", oa), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00157() string {
	t := lib.NewTable[string, lib.ID]()
	t.Put("x", lib.ID(3))
	t.Put("y", lib.ID(11))
	t.Put("x", lib.ID(2))
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.ID { calls++; return t.Or(k, lib.ID(11)) })
	m("x")
	m("x")
	m("q")
	var vals []lib.ID
	t.Each(func(k string, v lib.ID) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", lib.ID(3)), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00158() string {
	t := lib.NewTable[string, lib.Point]()
	t.Put("x", lib.Point{3, 4})
	t.Put("y", lib.Point{1, 2})
	t.Put("x", lib.Point{})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.Point { calls++; return t.Or(k, lib.Point{1, 2}) })
	m("x")
	m("x")
	m("q")
	var vals []lib.Point
	t.Each(func(k string, v lib.Point) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", lib.Point{3, 4}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00159() string {
	t := lib.NewTable[string, lib.Grid]()
	t.Put("x", lib.Grid{Cells: [2]int{3, 4}, N: 1})
	t.Put("y", lib.Grid{Cells: [2]int{1, 2}})
	t.Put("x", lib.Grid{N: 3})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.Grid { calls++; return t.Or(k, lib.Grid{Cells: [2]int{1, 2}}) })
	m("x")
	m("x")
	m("q")
	var vals []lib.Grid
	t.Each(func(k string, v lib.Grid) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", lib.Grid{Cells: [2]int{3, 4}, N: 1}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00160() string {
	t := lib.NewTable[string, *lib.Base]()
	t.Put("x", ba)
	t.Put("y", bb)
	t.Put("x", bc)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) *lib.Base { calls++; return t.Or(k, bb) })
	m("x")
	m("x")
	m("q")
	var vals []*lib.Base
	t.Each(func(k string, v *lib.Base) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", ba), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00161() string {
	t := lib.NewTable[string, lib.Handler]()
	t.Put("x", hA)
	t.Put("y", hB)
	t.Put("x", hC)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.Handler { calls++; return t.Or(k, hB) })
	m("x")
	m("x")
	m("q")
	var vals []lib.Handler
	t.Each(func(k string, v lib.Handler) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", hA), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00162() string {
	t := lib.NewTable[string, mid.Rec]()
	t.Put("x", mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	t.Put("y", mid.Rec{Code: 1})
	t.Put("x", mid.Rec{Base: lib.Base{Name: "t"}})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) mid.Rec { calls++; return t.Or(k, mid.Rec{Code: 1}) })
	m("x")
	m("x")
	m("q")
	var vals []mid.Rec
	t.Each(func(k string, v mid.Rec) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00163() string {
	t := lib.NewTable[string, mid.Level]()
	t.Put("x", mid.Level(3))
	t.Put("y", mid.Level(1))
	t.Put("x", mid.Level(2))
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) mid.Level { calls++; return t.Or(k, mid.Level(1)) })
	m("x")
	m("x")
	m("q")
	var vals []mid.Level
	t.Each(func(k string, v mid.Level) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", mid.Level(3)), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00164() string {
	t := lib.NewTable[string, time.Duration]()
	t.Put("x", 3 * time.Second)
	t.Put("y", time.Millisecond)
	t.Put("x", 2 * time.Minute)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) time.Duration { calls++; return t.Or(k, time.Millisecond) })
	m("x")
	m("x")
	m("q")
	var vals []time.Duration
	t.Each(func(k string, v time.Duration) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", 3 * time.Second), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00165() string {
	t := lib.NewTable[string, *bytes.Buffer]()
	t.Put("x", bufA)
	t.Put("y", bufB)
	t.Put("x", bufC)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) *bytes.Buffer { calls++; return t.Or(k, bufB) })
	m("x")
	m("x")
	m("q")
	var vals []*bytes.Buffer
	t.Each(func(k string, v *bytes.Buffer) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", bufA), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00166() string {
	t := lib.NewTable[string, netip.Addr]()
	t.Put("x", ipA)
	t.Put("y", ipB)
	t.Put("x", ipC)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) netip.Addr { calls++; return t.Or(k, ipB) })
	m("x")
	m("x")
	m("q")
	var vals []netip.Addr
	t.Each(func(k string, v netip.Addr) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", ipA), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00167() string {
	t := lib.NewTable[string, lib.Pair[int, string]]()
	t.Put("x", lib.Pair[int, string]{3, "x"})
	t.Put("y", lib.Pair[int, string]{1, "y"})
	t.Put("x", lib.Pair[int, string]{})
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.Pair[int, string] { calls++; return t.Or(k, lib.Pair[int, string]{1, "y"}) })
	m("x")
	m("x")
	m("q")
	var vals []lib.Pair[int, string]
	t.Each(func(k string, v lib.Pair[int, string]) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", lib.Pair[int, string]{3, "x"}), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00168() string {
	t := lib.NewTable[string, lib.Opt[Pt]]()
	t.Put("x", lib.Some(Pt{3, 4}))
	t.Put("y", lib.None[Pt]())
	t.Put("x", lib.Some(Pt{}))
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) lib.Opt[Pt] { calls++; return t.Or(k, lib.None[Pt]()) })
	m("x")
	m("x")
	m("q")
	var vals []lib.Opt[Pt]
	t.Each(func(k string, v lib.Opt[Pt]) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", lib.Some(Pt{3, 4})), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())
}

func u00169() string {
	v, err := lib.Safe(func() int { return 3 })
	w, err2 := lib.Safe(func() int { panic("boom") })
	m := lib.Must[int](1, nil)
	_, err3 := lib.Safe(func() int { return lib.Must[int](2, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[int](3), "; ", lib.Describe(int(1)), "; ", v, err, w, err2, m, err3)
}

func u00170() string {
	v, err := lib.Safe(func() string { return "b" })
	w, err2 := lib.Safe(func() string { panic("boom") })
	m := lib.Must[string]("a", nil)
	_, err3 := lib.Safe(func() string { return lib.Must[string]("c", errors.New("bad")) })
	return fmt.Sprint(lib.Describe[string]("b"), "; ", lib.Describe(string("a")), "; ", v, err, w, err2, m, err3)
}

func u00171() string {
	v, err := lib.Safe(func() MyInt { return MyInt(3) })
	w, err2 := lib.Safe(func() MyInt { panic("boom") })
	m := lib.Must[MyInt](MyInt(1), nil)
	_, err3 := lib.Safe(func() MyInt { return lib.Must[MyInt](MyInt(2), errors.New("bad")) })
	return fmt.Sprint(lib.Describe[MyInt](MyInt(3)), "; ", lib.Describe(MyInt(MyInt(1))), "; ", v, err, w, err2, m, err3)
}

func u00172() string {
	v, err := lib.Safe(func() Pt { return Pt{3, 4} })
	w, err2 := lib.Safe(func() Pt { panic("boom") })
	m := lib.Must[Pt](Pt{1, 2}, nil)
	_, err3 := lib.Safe(func() Pt { return lib.Must[Pt](Pt{5, 6}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[Pt](Pt{3, 4}), "; ", lib.Describe(Pt(Pt{1, 2})), "; ", v, err, w, err2, m, err3)
}

func u00173() string {
	v, err := lib.Safe(func() Arr { return Arr{[2]int{3, 4}, 1} })
	w, err2 := lib.Safe(func() Arr { panic("boom") })
	m := lib.Must[Arr](Arr{[2]int{1, 2}, 2}, nil)
	_, err3 := lib.Safe(func() Arr { return lib.Must[Arr](Arr{n: 3}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[Arr](Arr{[2]int{3, 4}, 1}), "; ", lib.Describe(Arr(Arr{[2]int{1, 2}, 2})), "; ", v, err, w, err2, m, err3)
}

func u00174() string {
	v, err := lib.Safe(func() *Pt { return pa })
	w, err2 := lib.Safe(func() *Pt { panic("boom") })
	m := lib.Must[*Pt](pb, nil)
	_, err3 := lib.Safe(func() *Pt { return lib.Must[*Pt](pc, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[*Pt](pa), "; ", lib.Describe((*Pt)(pb)), "; ", v, err, w, err2, m, err3)
}

func u00175() string {
	v, err := lib.Safe(func() Op { return opA })
	w, err2 := lib.Safe(func() Op { panic("boom") })
	m := lib.Must[Op](opB, nil)
	_, err3 := lib.Safe(func() Op { return lib.Must[Op](opC, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[Op](opA), "; ", lib.Describe(Op(opB)), "; ", v, err, w, err2, m, err3)
}

func u00176() string {
	v, err := lib.Safe(func() Own { return Own{lib.Base{Name: "a"}, 3} })
	w, err2 := lib.Safe(func() Own { panic("boom") })
	m := lib.Must[Own](Own{lib.Base{Name: "b"}, 1}, nil)
	_, err3 := lib.Safe(func() Own { return lib.Must[Own](Own{Rank: 2}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[Own](Own{lib.Base{Name: "a"}, 3}), "; ", lib.Describe(Own(Own{lib.Base{Name: "b"}, 1})), "; ", v, err, w, err2, m, err3)
}

func u00177() string {
	v, err := lib.Safe(func() *Own { return oa })
	w, err2 := lib.Safe(func() *Own { panic("boom") })
	m := lib.Must[*Own](ob, nil)
	_, err3 := lib.Safe(func() *Own { return lib.Must[*Own](oc, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[*Own](oa), "; ", lib.Describe((*Own)(ob)), "; ", v, err, w, err2, m, err3)
}

func u00178() string {
	v, err := lib.Safe(func() lib.ID { return lib.ID(3) })
	w, err2 := lib.Safe(func() lib.ID { panic("boom") })
	m := lib.Must[lib.ID](lib.ID(11), nil)
	_, err3 := lib.Safe(func() lib.ID { return lib.Must[lib.ID](lib.ID(2), errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.ID](lib.ID(3)), "; ", lib.Describe(lib.ID(lib.ID(11))), "; ", v, err, w, err2, m, err3)
}

func u00179() string {
	v, err := lib.Safe(func() lib.Point { return lib.Point{3, 4} })
	w, err2 := lib.Safe(func() lib.Point { panic("boom") })
	m := lib.Must[lib.Point](lib.Point{1, 2}, nil)
	_, err3 := lib.Safe(func() lib.Point { return lib.Must[lib.Point](lib.Point{}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.Point](lib.Point{3, 4}), "; ", lib.Describe(lib.Point(lib.Point{1, 2})), "; ", v, err, w, err2, m, err3)
}

func u00180() string {
	v, err := lib.Safe(func() lib.Grid { return lib.Grid{Cells: [2]int{3, 4}, N: 1} })
	w, err2 := lib.Safe(func() lib.Grid { panic("boom") })
	m := lib.Must[lib.Grid](lib.Grid{Cells: [2]int{1, 2}}, nil)
	_, err3 := lib.Safe(func() lib.Grid { return lib.Must[lib.Grid](lib.Grid{N: 3}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), "; ", lib.Describe(lib.Grid(lib.Grid{Cells: [2]int{1, 2}})), "; ", v, err, w, err2, m, err3)
}

func u00181() string {
	v, err := lib.Safe(func() *lib.Base { return ba })
	w, err2 := lib.Safe(func() *lib.Base { panic("boom") })
	m := lib.Must[*lib.Base](bb, nil)
	_, err3 := lib.Safe(func() *lib.Base { return lib.Must[*lib.Base](bc, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[*lib.Base](ba), "; ", lib.Describe((*lib.Base)(bb)), "; ", v, err, w, err2, m, err3)
}

func u00182() string {
	v, err := lib.Safe(func() lib.Handler { return hA })
	w, err2 := lib.Safe(func() lib.Handler { panic("boom") })
	m := lib.Must[lib.Handler](hB, nil)
	_, err3 := lib.Safe(func() lib.Handler { return lib.Must[lib.Handler](hC, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.Handler](hA), "; ", lib.Describe(lib.Handler(hB)), "; ", v, err, w, err2, m, err3)
}

func u00183() string {
	v, err := lib.Safe(func() mid.Rec { return mid.Rec{Base: lib.Base{Name: "r"}, Code: 3} })
	w, err2 := lib.Safe(func() mid.Rec { panic("boom") })
	m := lib.Must[mid.Rec](mid.Rec{Code: 1}, nil)
	_, err3 := lib.Safe(func() mid.Rec { return lib.Must[mid.Rec](mid.Rec{Base: lib.Base{Name: "t"}}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), "; ", lib.Describe(mid.Rec(mid.Rec{Code: 1})), "; ", v, err, w, err2, m, err3)
}

func u00184() string {
	v, err := lib.Safe(func() mid.Level { return mid.Level(3) })
	w, err2 := lib.Safe(func() mid.Level { panic("boom") })
	m := lib.Must[mid.Level](mid.Level(1), nil)
	_, err3 := lib.Safe(func() mid.Level { return lib.Must[mid.Level](mid.Level(2), errors.New("bad")) })
	return fmt.Sprint(lib.Describe[mid.Level](mid.Level(3)), "; ", lib.Describe(mid.Level(mid.Level(1))), "; ", v, err, w, err2, m, err3)
}

func u00185() string {
	v, err := lib.Safe(func() time.Duration { return 3 * time.Second })
	w, err2 := lib.Safe(func() time.Duration { panic("boom") })
	m := lib.Must[time.Duration](time.Millisecond, nil)
	_, err3 := lib.Safe(func() time.Duration { return lib.Must[time.Duration](2 * time.Minute, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[time.Duration](3 * time.Second), "; ", lib.Describe(time.Duration(time.Millisecond)), "; ", v, err, w, err2, m, err3)
}

func u00186() string {
	v, err := lib.Safe(func() *bytes.Buffer { return bufA })
	w, err2 := lib.Safe(func() *bytes.Buffer { panic("boom") })
	m := lib.Must[*bytes.Buffer](bufB, nil)
	_, err3 := lib.Safe(func() *bytes.Buffer { return lib.Must[*bytes.Buffer](bufC, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[*bytes.Buffer](bufA), "; ", lib.Describe((*bytes.Buffer)(bufB)), "; ", v, err, w, err2, m, err3)
}

func u00187() string {
	v, err := lib.Safe(func() netip.Addr { return ipA })
	w, err2 := lib.Safe(func() netip.Addr { panic("boom") })
	m := lib.Must[netip.Addr](ipB, nil)
	_, err3 := lib.Safe(func() netip.Addr { return lib.Must[netip.Addr](ipC, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[netip.Addr](ipA), "; ", lib.Describe(netip.Addr(ipB)), "; ", v, err, w, err2, m, err3)
}

func u00188() string {
	v, err := lib.Safe(func() lib.Pair[int, string] { return lib.Pair[int, string]{3, "x"} })
	w, err2 := lib.Safe(func() lib.Pair[int, string] { panic("boom") })
	m := lib.Must[lib.Pair[int, string]](lib.Pair[int, string]{1, "y"}, nil)
	_, err3 := lib.Safe(func() lib.Pair[int, string] { return lib.Must[lib.Pair[int, string]](lib.Pair[int, string]{}, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), "; ", lib.Describe(lib.Pair[int, string](lib.Pair[int, string]{1, "y"})), "; ", v, err, w, err2, m, err3)
}

func u00189() string {
	v, err := lib.Safe(func() lib.Opt[Pt] { return lib.Some(Pt{3, 4}) })
	w, err2 := lib.Safe(func() lib.Opt[Pt] { panic("boom") })
	m := lib.Must[lib.Opt[Pt]](lib.None[Pt](), nil)
	_, err3 := lib.Safe(func() lib.Opt[Pt] { return lib.Must[lib.Opt[Pt]](lib.Some(Pt{}), errors.New("bad")) })
	return fmt.Sprint(lib.Describe[lib.Opt[Pt]](lib.Some(Pt{3, 4})), "; ", lib.Describe(lib.Opt[Pt](lib.None[Pt]())), "; ", v, err, w, err2, m, err3)
}

func u00190() string {
	return lib.Describe(lib.Zero[int]())
}

func u00191() string {
	return lib.Describe(lib.Zero[string]())
}

func u00192() string {
	return lib.Describe(lib.Zero[MyInt]())
}

func u00193() string {
	return lib.Describe(lib.Zero[Pt]())
}

func u00194() string {
	return lib.Describe(lib.Zero[Arr]())
}

func u00195() string {
	return lib.Describe(lib.Zero[*Pt]())
}

func u00196() string {
	return lib.Describe(lib.Zero[Op]())
}

func u00197() string {
	return lib.Describe(lib.Zero[Own]())
}

func u00198() string {
	return lib.Describe(lib.Zero[*Own]())
}

func u00199() string {
	return lib.Describe(lib.Zero[lib.ID]())
}

func u00200() string {
	return lib.Describe(lib.Zero[lib.Point]())
}

func u00201() string {
	return lib.Describe(lib.Zero[lib.Grid]())
}

func u00202() string {
	return lib.Describe(lib.Zero[*lib.Base]())
}

func u00203() string {
	return lib.Describe(lib.Zero[lib.Handler]())
}

func u00204() string {
	return lib.Describe(lib.Zero[mid.Rec]())
}

func u00205() string {
	return lib.Describe(lib.Zero[mid.Level]())
}

func u00206() string {
	return lib.Describe(lib.Zero[time.Duration]())
}

func u00207() string {
	return lib.Describe(lib.Zero[*bytes.Buffer]())
}

func u00208() string {
	return lib.Describe(lib.Zero[netip.Addr]())
}

func u00209() string {
	return lib.Describe(lib.Zero[lib.Pair[int, string]]())
}

func u00210() string {
	return lib.Describe(lib.Zero[lib.Opt[Pt]]())
}

func u00211() string {
	sh := Shelf[int]{Box: *lib.NewBox[int](3), label: "s"}
	sh.Set(1)
	ps := &sh
	ps.Set(2)
	cp := sh
	cp.Set(3)
	get := sh.Get
	ct := Counted[int]{Stack: &lib.Stack[int]{}}
	ct.Push(3)
	ct.PushAll(1, 2)
	var c lib.Container[int] = &ct
	c.Push(3)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00212() string {
	sh := Shelf[string]{Box: *lib.NewBox[string]("b"), label: "s"}
	sh.Set("a")
	ps := &sh
	ps.Set("c")
	cp := sh
	cp.Set("b")
	get := sh.Get
	ct := Counted[string]{Stack: &lib.Stack[string]{}}
	ct.Push("b")
	ct.PushAll("a", "c")
	var c lib.Container[string] = &ct
	c.Push("b")
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00213() string {
	sh := Shelf[MyInt]{Box: *lib.NewBox[MyInt](MyInt(3)), label: "s"}
	sh.Set(MyInt(1))
	ps := &sh
	ps.Set(MyInt(2))
	cp := sh
	cp.Set(MyInt(3))
	get := sh.Get
	ct := Counted[MyInt]{Stack: &lib.Stack[MyInt]{}}
	ct.Push(MyInt(3))
	ct.PushAll(MyInt(1), MyInt(2))
	var c lib.Container[MyInt] = &ct
	c.Push(MyInt(3))
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00214() string {
	sh := Shelf[Pt]{Box: *lib.NewBox[Pt](Pt{3, 4}), label: "s"}
	sh.Set(Pt{1, 2})
	ps := &sh
	ps.Set(Pt{5, 6})
	cp := sh
	cp.Set(Pt{3, 4})
	get := sh.Get
	ct := Counted[Pt]{Stack: &lib.Stack[Pt]{}}
	ct.Push(Pt{3, 4})
	ct.PushAll(Pt{1, 2}, Pt{5, 6})
	var c lib.Container[Pt] = &ct
	c.Push(Pt{3, 4})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00215() string {
	sh := Shelf[Arr]{Box: *lib.NewBox[Arr](Arr{[2]int{3, 4}, 1}), label: "s"}
	sh.Set(Arr{[2]int{1, 2}, 2})
	ps := &sh
	ps.Set(Arr{n: 3})
	cp := sh
	cp.Set(Arr{[2]int{3, 4}, 1})
	get := sh.Get
	ct := Counted[Arr]{Stack: &lib.Stack[Arr]{}}
	ct.Push(Arr{[2]int{3, 4}, 1})
	ct.PushAll(Arr{[2]int{1, 2}, 2}, Arr{n: 3})
	var c lib.Container[Arr] = &ct
	c.Push(Arr{[2]int{3, 4}, 1})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00216() string {
	sh := Shelf[*Pt]{Box: *lib.NewBox[*Pt](pa), label: "s"}
	sh.Set(pb)
	ps := &sh
	ps.Set(pc)
	cp := sh
	cp.Set(pa)
	get := sh.Get
	ct := Counted[*Pt]{Stack: &lib.Stack[*Pt]{}}
	ct.Push(pa)
	ct.PushAll(pb, pc)
	var c lib.Container[*Pt] = &ct
	c.Push(pa)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00217() string {
	sh := Shelf[Op]{Box: *lib.NewBox[Op](opA), label: "s"}
	sh.Set(opB)
	ps := &sh
	ps.Set(opC)
	cp := sh
	cp.Set(opA)
	get := sh.Get
	ct := Counted[Op]{Stack: &lib.Stack[Op]{}}
	ct.Push(opA)
	ct.PushAll(opB, opC)
	var c lib.Container[Op] = &ct
	c.Push(opA)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00218() string {
	sh := Shelf[Own]{Box: *lib.NewBox[Own](Own{lib.Base{Name: "a"}, 3}), label: "s"}
	sh.Set(Own{lib.Base{Name: "b"}, 1})
	ps := &sh
	ps.Set(Own{Rank: 2})
	cp := sh
	cp.Set(Own{lib.Base{Name: "a"}, 3})
	get := sh.Get
	ct := Counted[Own]{Stack: &lib.Stack[Own]{}}
	ct.Push(Own{lib.Base{Name: "a"}, 3})
	ct.PushAll(Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2})
	var c lib.Container[Own] = &ct
	c.Push(Own{lib.Base{Name: "a"}, 3})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00219() string {
	sh := Shelf[*Own]{Box: *lib.NewBox[*Own](oa), label: "s"}
	sh.Set(ob)
	ps := &sh
	ps.Set(oc)
	cp := sh
	cp.Set(oa)
	get := sh.Get
	ct := Counted[*Own]{Stack: &lib.Stack[*Own]{}}
	ct.Push(oa)
	ct.PushAll(ob, oc)
	var c lib.Container[*Own] = &ct
	c.Push(oa)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00220() string {
	sh := Shelf[lib.ID]{Box: *lib.NewBox[lib.ID](lib.ID(3)), label: "s"}
	sh.Set(lib.ID(11))
	ps := &sh
	ps.Set(lib.ID(2))
	cp := sh
	cp.Set(lib.ID(3))
	get := sh.Get
	ct := Counted[lib.ID]{Stack: &lib.Stack[lib.ID]{}}
	ct.Push(lib.ID(3))
	ct.PushAll(lib.ID(11), lib.ID(2))
	var c lib.Container[lib.ID] = &ct
	c.Push(lib.ID(3))
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00221() string {
	sh := Shelf[lib.Point]{Box: *lib.NewBox[lib.Point](lib.Point{3, 4}), label: "s"}
	sh.Set(lib.Point{1, 2})
	ps := &sh
	ps.Set(lib.Point{})
	cp := sh
	cp.Set(lib.Point{3, 4})
	get := sh.Get
	ct := Counted[lib.Point]{Stack: &lib.Stack[lib.Point]{}}
	ct.Push(lib.Point{3, 4})
	ct.PushAll(lib.Point{1, 2}, lib.Point{})
	var c lib.Container[lib.Point] = &ct
	c.Push(lib.Point{3, 4})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00222() string {
	sh := Shelf[lib.Grid]{Box: *lib.NewBox[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), label: "s"}
	sh.Set(lib.Grid{Cells: [2]int{1, 2}})
	ps := &sh
	ps.Set(lib.Grid{N: 3})
	cp := sh
	cp.Set(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	get := sh.Get
	ct := Counted[lib.Grid]{Stack: &lib.Stack[lib.Grid]{}}
	ct.Push(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	ct.PushAll(lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3})
	var c lib.Container[lib.Grid] = &ct
	c.Push(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00223() string {
	sh := Shelf[*lib.Base]{Box: *lib.NewBox[*lib.Base](ba), label: "s"}
	sh.Set(bb)
	ps := &sh
	ps.Set(bc)
	cp := sh
	cp.Set(ba)
	get := sh.Get
	ct := Counted[*lib.Base]{Stack: &lib.Stack[*lib.Base]{}}
	ct.Push(ba)
	ct.PushAll(bb, bc)
	var c lib.Container[*lib.Base] = &ct
	c.Push(ba)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00224() string {
	sh := Shelf[lib.Handler]{Box: *lib.NewBox[lib.Handler](hA), label: "s"}
	sh.Set(hB)
	ps := &sh
	ps.Set(hC)
	cp := sh
	cp.Set(hA)
	get := sh.Get
	ct := Counted[lib.Handler]{Stack: &lib.Stack[lib.Handler]{}}
	ct.Push(hA)
	ct.PushAll(hB, hC)
	var c lib.Container[lib.Handler] = &ct
	c.Push(hA)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00225() string {
	sh := Shelf[mid.Rec]{Box: *lib.NewBox[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), label: "s"}
	sh.Set(mid.Rec{Code: 1})
	ps := &sh
	ps.Set(mid.Rec{Base: lib.Base{Name: "t"}})
	cp := sh
	cp.Set(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	get := sh.Get
	ct := Counted[mid.Rec]{Stack: &lib.Stack[mid.Rec]{}}
	ct.Push(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	ct.PushAll(mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}})
	var c lib.Container[mid.Rec] = &ct
	c.Push(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00226() string {
	sh := Shelf[mid.Level]{Box: *lib.NewBox[mid.Level](mid.Level(3)), label: "s"}
	sh.Set(mid.Level(1))
	ps := &sh
	ps.Set(mid.Level(2))
	cp := sh
	cp.Set(mid.Level(3))
	get := sh.Get
	ct := Counted[mid.Level]{Stack: &lib.Stack[mid.Level]{}}
	ct.Push(mid.Level(3))
	ct.PushAll(mid.Level(1), mid.Level(2))
	var c lib.Container[mid.Level] = &ct
	c.Push(mid.Level(3))
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00227() string {
	sh := Shelf[time.Duration]{Box: *lib.NewBox[time.Duration](3 * time.Second), label: "s"}
	sh.Set(time.Millisecond)
	ps := &sh
	ps.Set(2 * time.Minute)
	cp := sh
	cp.Set(3 * time.Second)
	get := sh.Get
	ct := Counted[time.Duration]{Stack: &lib.Stack[time.Duration]{}}
	ct.Push(3 * time.Second)
	ct.PushAll(time.Millisecond, 2 * time.Minute)
	var c lib.Container[time.Duration] = &ct
	c.Push(3 * time.Second)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00228() string {
	sh := Shelf[*bytes.Buffer]{Box: *lib.NewBox[*bytes.Buffer](bufA), label: "s"}
	sh.Set(bufB)
	ps := &sh
	ps.Set(bufC)
	cp := sh
	cp.Set(bufA)
	get := sh.Get
	ct := Counted[*bytes.Buffer]{Stack: &lib.Stack[*bytes.Buffer]{}}
	ct.Push(bufA)
	ct.PushAll(bufB, bufC)
	var c lib.Container[*bytes.Buffer] = &ct
	c.Push(bufA)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00229() string {
	sh := Shelf[netip.Addr]{Box: *lib.NewBox[netip.Addr](ipA), label: "s"}
	sh.Set(ipB)
	ps := &sh
	ps.Set(ipC)
	cp := sh
	cp.Set(ipA)
	get := sh.Get
	ct := Counted[netip.Addr]{Stack: &lib.Stack[netip.Addr]{}}
	ct.Push(ipA)
	ct.PushAll(ipB, ipC)
	var c lib.Container[netip.Addr] = &ct
	c.Push(ipA)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00230() string {
	sh := Shelf[lib.Pair[int, string]]{Box: *lib.NewBox[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), label: "s"}
	sh.Set(lib.Pair[int, string]{1, "y"})
	ps := &sh
	ps.Set(lib.Pair[int, string]{})
	cp := sh
	cp.Set(lib.Pair[int, string]{3, "x"})
	get := sh.Get
	ct := Counted[lib.Pair[int, string]]{Stack: &lib.Stack[lib.Pair[int, string]]{}}
	ct.Push(lib.Pair[int, string]{3, "x"})
	ct.PushAll(lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{})
	var c lib.Container[lib.Pair[int, string]] = &ct
	c.Push(lib.Pair[int, string]{3, "x"})
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00231() string {
	sh := Shelf[lib.Opt[Pt]]{Box: *lib.NewBox[lib.Opt[Pt]](lib.Some(Pt{3, 4})), label: "s"}
	sh.Set(lib.None[Pt]())
	ps := &sh
	ps.Set(lib.Some(Pt{}))
	cp := sh
	cp.Set(lib.Some(Pt{3, 4}))
	get := sh.Get
	ct := Counted[lib.Opt[Pt]]{Stack: &lib.Stack[lib.Opt[Pt]]{}}
	ct.Push(lib.Some(Pt{3, 4}))
	ct.PushAll(lib.None[Pt](), lib.Some(Pt{}))
	var c lib.Container[lib.Opt[Pt]] = &ct
	c.Push(lib.Some(Pt{3, 4}))
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())
}

func u00232() string {
	r := mid.NewRegistry[int](3, "n1", "n2")
	r.Set(1)
	desc := r.Describe
	r.Set(2)
	var q mid.Queue[int]
	q.Push(3)
	q.Push(1)
	v, ok := q.Pop()
	q.Push(2)
	w, _ := q.Pop()
	c := mid.NewQueue[int](3, 1)
	c.Push(2)
	_, isQ := c.(*mid.Queue[int])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00233() string {
	r := mid.NewRegistry[string]("b", "n1", "n2")
	r.Set("a")
	desc := r.Describe
	r.Set("c")
	var q mid.Queue[string]
	q.Push("b")
	q.Push("a")
	v, ok := q.Pop()
	q.Push("c")
	w, _ := q.Pop()
	c := mid.NewQueue[string]("b", "a")
	c.Push("c")
	_, isQ := c.(*mid.Queue[string])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00234() string {
	r := mid.NewRegistry[MyInt](MyInt(3), "n1", "n2")
	r.Set(MyInt(1))
	desc := r.Describe
	r.Set(MyInt(2))
	var q mid.Queue[MyInt]
	q.Push(MyInt(3))
	q.Push(MyInt(1))
	v, ok := q.Pop()
	q.Push(MyInt(2))
	w, _ := q.Pop()
	c := mid.NewQueue[MyInt](MyInt(3), MyInt(1))
	c.Push(MyInt(2))
	_, isQ := c.(*mid.Queue[MyInt])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00235() string {
	r := mid.NewRegistry[Pt](Pt{3, 4}, "n1", "n2")
	r.Set(Pt{1, 2})
	desc := r.Describe
	r.Set(Pt{5, 6})
	var q mid.Queue[Pt]
	q.Push(Pt{3, 4})
	q.Push(Pt{1, 2})
	v, ok := q.Pop()
	q.Push(Pt{5, 6})
	w, _ := q.Pop()
	c := mid.NewQueue[Pt](Pt{3, 4}, Pt{1, 2})
	c.Push(Pt{5, 6})
	_, isQ := c.(*mid.Queue[Pt])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00236() string {
	r := mid.NewRegistry[Arr](Arr{[2]int{3, 4}, 1}, "n1", "n2")
	r.Set(Arr{[2]int{1, 2}, 2})
	desc := r.Describe
	r.Set(Arr{n: 3})
	var q mid.Queue[Arr]
	q.Push(Arr{[2]int{3, 4}, 1})
	q.Push(Arr{[2]int{1, 2}, 2})
	v, ok := q.Pop()
	q.Push(Arr{n: 3})
	w, _ := q.Pop()
	c := mid.NewQueue[Arr](Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2})
	c.Push(Arr{n: 3})
	_, isQ := c.(*mid.Queue[Arr])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00237() string {
	r := mid.NewRegistry[*Pt](pa, "n1", "n2")
	r.Set(pb)
	desc := r.Describe
	r.Set(pc)
	var q mid.Queue[*Pt]
	q.Push(pa)
	q.Push(pb)
	v, ok := q.Pop()
	q.Push(pc)
	w, _ := q.Pop()
	c := mid.NewQueue[*Pt](pa, pb)
	c.Push(pc)
	_, isQ := c.(*mid.Queue[*Pt])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00238() string {
	r := mid.NewRegistry[Op](opA, "n1", "n2")
	r.Set(opB)
	desc := r.Describe
	r.Set(opC)
	var q mid.Queue[Op]
	q.Push(opA)
	q.Push(opB)
	v, ok := q.Pop()
	q.Push(opC)
	w, _ := q.Pop()
	c := mid.NewQueue[Op](opA, opB)
	c.Push(opC)
	_, isQ := c.(*mid.Queue[Op])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00239() string {
	r := mid.NewRegistry[Own](Own{lib.Base{Name: "a"}, 3}, "n1", "n2")
	r.Set(Own{lib.Base{Name: "b"}, 1})
	desc := r.Describe
	r.Set(Own{Rank: 2})
	var q mid.Queue[Own]
	q.Push(Own{lib.Base{Name: "a"}, 3})
	q.Push(Own{lib.Base{Name: "b"}, 1})
	v, ok := q.Pop()
	q.Push(Own{Rank: 2})
	w, _ := q.Pop()
	c := mid.NewQueue[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1})
	c.Push(Own{Rank: 2})
	_, isQ := c.(*mid.Queue[Own])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00240() string {
	r := mid.NewRegistry[*Own](oa, "n1", "n2")
	r.Set(ob)
	desc := r.Describe
	r.Set(oc)
	var q mid.Queue[*Own]
	q.Push(oa)
	q.Push(ob)
	v, ok := q.Pop()
	q.Push(oc)
	w, _ := q.Pop()
	c := mid.NewQueue[*Own](oa, ob)
	c.Push(oc)
	_, isQ := c.(*mid.Queue[*Own])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00241() string {
	r := mid.NewRegistry[lib.ID](lib.ID(3), "n1", "n2")
	r.Set(lib.ID(11))
	desc := r.Describe
	r.Set(lib.ID(2))
	var q mid.Queue[lib.ID]
	q.Push(lib.ID(3))
	q.Push(lib.ID(11))
	v, ok := q.Pop()
	q.Push(lib.ID(2))
	w, _ := q.Pop()
	c := mid.NewQueue[lib.ID](lib.ID(3), lib.ID(11))
	c.Push(lib.ID(2))
	_, isQ := c.(*mid.Queue[lib.ID])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00242() string {
	r := mid.NewRegistry[lib.Point](lib.Point{3, 4}, "n1", "n2")
	r.Set(lib.Point{1, 2})
	desc := r.Describe
	r.Set(lib.Point{})
	var q mid.Queue[lib.Point]
	q.Push(lib.Point{3, 4})
	q.Push(lib.Point{1, 2})
	v, ok := q.Pop()
	q.Push(lib.Point{})
	w, _ := q.Pop()
	c := mid.NewQueue[lib.Point](lib.Point{3, 4}, lib.Point{1, 2})
	c.Push(lib.Point{})
	_, isQ := c.(*mid.Queue[lib.Point])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00243() string {
	r := mid.NewRegistry[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, "n1", "n2")
	r.Set(lib.Grid{Cells: [2]int{1, 2}})
	desc := r.Describe
	r.Set(lib.Grid{N: 3})
	var q mid.Queue[lib.Grid]
	q.Push(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	q.Push(lib.Grid{Cells: [2]int{1, 2}})
	v, ok := q.Pop()
	q.Push(lib.Grid{N: 3})
	w, _ := q.Pop()
	c := mid.NewQueue[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}})
	c.Push(lib.Grid{N: 3})
	_, isQ := c.(*mid.Queue[lib.Grid])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00244() string {
	r := mid.NewRegistry[*lib.Base](ba, "n1", "n2")
	r.Set(bb)
	desc := r.Describe
	r.Set(bc)
	var q mid.Queue[*lib.Base]
	q.Push(ba)
	q.Push(bb)
	v, ok := q.Pop()
	q.Push(bc)
	w, _ := q.Pop()
	c := mid.NewQueue[*lib.Base](ba, bb)
	c.Push(bc)
	_, isQ := c.(*mid.Queue[*lib.Base])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00245() string {
	r := mid.NewRegistry[lib.Handler](hA, "n1", "n2")
	r.Set(hB)
	desc := r.Describe
	r.Set(hC)
	var q mid.Queue[lib.Handler]
	q.Push(hA)
	q.Push(hB)
	v, ok := q.Pop()
	q.Push(hC)
	w, _ := q.Pop()
	c := mid.NewQueue[lib.Handler](hA, hB)
	c.Push(hC)
	_, isQ := c.(*mid.Queue[lib.Handler])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00246() string {
	r := mid.NewRegistry[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, "n1", "n2")
	r.Set(mid.Rec{Code: 1})
	desc := r.Describe
	r.Set(mid.Rec{Base: lib.Base{Name: "t"}})
	var q mid.Queue[mid.Rec]
	q.Push(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	q.Push(mid.Rec{Code: 1})
	v, ok := q.Pop()
	q.Push(mid.Rec{Base: lib.Base{Name: "t"}})
	w, _ := q.Pop()
	c := mid.NewQueue[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1})
	c.Push(mid.Rec{Base: lib.Base{Name: "t"}})
	_, isQ := c.(*mid.Queue[mid.Rec])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00247() string {
	r := mid.NewRegistry[mid.Level](mid.Level(3), "n1", "n2")
	r.Set(mid.Level(1))
	desc := r.Describe
	r.Set(mid.Level(2))
	var q mid.Queue[mid.Level]
	q.Push(mid.Level(3))
	q.Push(mid.Level(1))
	v, ok := q.Pop()
	q.Push(mid.Level(2))
	w, _ := q.Pop()
	c := mid.NewQueue[mid.Level](mid.Level(3), mid.Level(1))
	c.Push(mid.Level(2))
	_, isQ := c.(*mid.Queue[mid.Level])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00248() string {
	r := mid.NewRegistry[time.Duration](3 * time.Second, "n1", "n2")
	r.Set(time.Millisecond)
	desc := r.Describe
	r.Set(2 * time.Minute)
	var q mid.Queue[time.Duration]
	q.Push(3 * time.Second)
	q.Push(time.Millisecond)
	v, ok := q.Pop()
	q.Push(2 * time.Minute)
	w, _ := q.Pop()
	c := mid.NewQueue[time.Duration](3 * time.Second, time.Millisecond)
	c.Push(2 * time.Minute)
	_, isQ := c.(*mid.Queue[time.Duration])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00249() string {
	r := mid.NewRegistry[*bytes.Buffer](bufA, "n1", "n2")
	r.Set(bufB)
	desc := r.Describe
	r.Set(bufC)
	var q mid.Queue[*bytes.Buffer]
	q.Push(bufA)
	q.Push(bufB)
	v, ok := q.Pop()
	q.Push(bufC)
	w, _ := q.Pop()
	c := mid.NewQueue[*bytes.Buffer](bufA, bufB)
	c.Push(bufC)
	_, isQ := c.(*mid.Queue[*bytes.Buffer])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00250() string {
	r := mid.NewRegistry[netip.Addr](ipA, "n1", "n2")
	r.Set(ipB)
	desc := r.Describe
	r.Set(ipC)
	var q mid.Queue[netip.Addr]
	q.Push(ipA)
	q.Push(ipB)
	v, ok := q.Pop()
	q.Push(ipC)
	w, _ := q.Pop()
	c := mid.NewQueue[netip.Addr](ipA, ipB)
	c.Push(ipC)
	_, isQ := c.(*mid.Queue[netip.Addr])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00251() string {
	r := mid.NewRegistry[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, "n1", "n2")
	r.Set(lib.Pair[int, string]{1, "y"})
	desc := r.Describe
	r.Set(lib.Pair[int, string]{})
	var q mid.Queue[lib.Pair[int, string]]
	q.Push(lib.Pair[int, string]{3, "x"})
	q.Push(lib.Pair[int, string]{1, "y"})
	v, ok := q.Pop()
	q.Push(lib.Pair[int, string]{})
	w, _ := q.Pop()
	c := mid.NewQueue[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"})
	c.Push(lib.Pair[int, string]{})
	_, isQ := c.(*mid.Queue[lib.Pair[int, string]])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00252() string {
	r := mid.NewRegistry[lib.Opt[Pt]](lib.Some(Pt{3, 4}), "n1", "n2")
	r.Set(lib.None[Pt]())
	desc := r.Describe
	r.Set(lib.Some(Pt{}))
	var q mid.Queue[lib.Opt[Pt]]
	q.Push(lib.Some(Pt{3, 4}))
	q.Push(lib.None[Pt]())
	v, ok := q.Pop()
	q.Push(lib.Some(Pt{}))
	w, _ := q.Pop()
	c := mid.NewQueue[lib.Opt[Pt]](lib.Some(Pt{3, 4}), lib.None[Pt]())
	c.Push(lib.Some(Pt{}))
	_, isQ := c.(*mid.Queue[lib.Opt[Pt]])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)
}

func u00253() string {
	other := int(1)
	b := mid.Boxed[int](3, func(int) int { return other }, lib.Ident[int])
	ps := mid.PairUp[int](3, 1, 2)
	lift := mid.Lift(func(v int) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[int](2)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[int](3)).OrElse("none"), lift(lib.None[int]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00254() string {
	other := string("a")
	b := mid.Boxed[string]("b", func(string) string { return other }, lib.Ident[string])
	ps := mid.PairUp[string]("b", "a", "c")
	lift := mid.Lift(func(v string) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[string]("c")
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[string]("b")).OrElse("none"), lift(lib.None[string]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00255() string {
	other := MyInt(MyInt(1))
	b := mid.Boxed[MyInt](MyInt(3), func(MyInt) MyInt { return other }, lib.Ident[MyInt])
	ps := mid.PairUp[MyInt](MyInt(3), MyInt(1), MyInt(2))
	lift := mid.Lift(func(v MyInt) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[MyInt](MyInt(2))
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[MyInt](MyInt(3))).OrElse("none"), lift(lib.None[MyInt]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00256() string {
	other := Pt(Pt{1, 2})
	b := mid.Boxed[Pt](Pt{3, 4}, func(Pt) Pt { return other }, lib.Ident[Pt])
	ps := mid.PairUp[Pt](Pt{3, 4}, Pt{1, 2}, Pt{5, 6})
	lift := mid.Lift(func(v Pt) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[Pt](Pt{5, 6})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[Pt](Pt{3, 4})).OrElse("none"), lift(lib.None[Pt]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00257() string {
	other := Arr(Arr{[2]int{1, 2}, 2})
	b := mid.Boxed[Arr](Arr{[2]int{3, 4}, 1}, func(Arr) Arr { return other }, lib.Ident[Arr])
	ps := mid.PairUp[Arr](Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3})
	lift := mid.Lift(func(v Arr) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[Arr](Arr{n: 3})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[Arr](Arr{[2]int{3, 4}, 1})).OrElse("none"), lift(lib.None[Arr]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00258() string {
	other := (*Pt)(pb)
	b := mid.Boxed[*Pt](pa, func(*Pt) *Pt { return other }, lib.Ident[*Pt])
	ps := mid.PairUp[*Pt](pa, pb, pc)
	lift := mid.Lift(func(v *Pt) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[*Pt](pc)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[*Pt](pa)).OrElse("none"), lift(lib.None[*Pt]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00259() string {
	other := Op(opB)
	b := mid.Boxed[Op](opA, func(Op) Op { return other }, lib.Ident[Op])
	ps := mid.PairUp[Op](opA, opB, opC)
	lift := mid.Lift(func(v Op) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[Op](opC)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[Op](opA)).OrElse("none"), lift(lib.None[Op]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00260() string {
	other := Own(Own{lib.Base{Name: "b"}, 1})
	b := mid.Boxed[Own](Own{lib.Base{Name: "a"}, 3}, func(Own) Own { return other }, lib.Ident[Own])
	ps := mid.PairUp[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2})
	lift := mid.Lift(func(v Own) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[Own](Own{Rank: 2})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[Own](Own{lib.Base{Name: "a"}, 3})).OrElse("none"), lift(lib.None[Own]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00261() string {
	other := (*Own)(ob)
	b := mid.Boxed[*Own](oa, func(*Own) *Own { return other }, lib.Ident[*Own])
	ps := mid.PairUp[*Own](oa, ob, oc)
	lift := mid.Lift(func(v *Own) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[*Own](oc)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[*Own](oa)).OrElse("none"), lift(lib.None[*Own]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00262() string {
	other := lib.ID(lib.ID(11))
	b := mid.Boxed[lib.ID](lib.ID(3), func(lib.ID) lib.ID { return other }, lib.Ident[lib.ID])
	ps := mid.PairUp[lib.ID](lib.ID(3), lib.ID(11), lib.ID(2))
	lift := mid.Lift(func(v lib.ID) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.ID](lib.ID(2))
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.ID](lib.ID(3))).OrElse("none"), lift(lib.None[lib.ID]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00263() string {
	other := lib.Point(lib.Point{1, 2})
	b := mid.Boxed[lib.Point](lib.Point{3, 4}, func(lib.Point) lib.Point { return other }, lib.Ident[lib.Point])
	ps := mid.PairUp[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{})
	lift := mid.Lift(func(v lib.Point) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.Point](lib.Point{})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.Point](lib.Point{3, 4})).OrElse("none"), lift(lib.None[lib.Point]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00264() string {
	other := lib.Grid(lib.Grid{Cells: [2]int{1, 2}})
	b := mid.Boxed[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, func(lib.Grid) lib.Grid { return other }, lib.Ident[lib.Grid])
	ps := mid.PairUp[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3})
	lift := mid.Lift(func(v lib.Grid) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.Grid](lib.Grid{N: 3})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1})).OrElse("none"), lift(lib.None[lib.Grid]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00265() string {
	other := (*lib.Base)(bb)
	b := mid.Boxed[*lib.Base](ba, func(*lib.Base) *lib.Base { return other }, lib.Ident[*lib.Base])
	ps := mid.PairUp[*lib.Base](ba, bb, bc)
	lift := mid.Lift(func(v *lib.Base) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[*lib.Base](bc)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[*lib.Base](ba)).OrElse("none"), lift(lib.None[*lib.Base]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00266() string {
	other := lib.Handler(hB)
	b := mid.Boxed[lib.Handler](hA, func(lib.Handler) lib.Handler { return other }, lib.Ident[lib.Handler])
	ps := mid.PairUp[lib.Handler](hA, hB, hC)
	lift := mid.Lift(func(v lib.Handler) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.Handler](hC)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.Handler](hA)).OrElse("none"), lift(lib.None[lib.Handler]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00267() string {
	other := mid.Rec(mid.Rec{Code: 1})
	b := mid.Boxed[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, func(mid.Rec) mid.Rec { return other }, lib.Ident[mid.Rec])
	ps := mid.PairUp[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}})
	lift := mid.Lift(func(v mid.Rec) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[mid.Rec](mid.Rec{Base: lib.Base{Name: "t"}})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})).OrElse("none"), lift(lib.None[mid.Rec]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00268() string {
	other := mid.Level(mid.Level(1))
	b := mid.Boxed[mid.Level](mid.Level(3), func(mid.Level) mid.Level { return other }, lib.Ident[mid.Level])
	ps := mid.PairUp[mid.Level](mid.Level(3), mid.Level(1), mid.Level(2))
	lift := mid.Lift(func(v mid.Level) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[mid.Level](mid.Level(2))
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[mid.Level](mid.Level(3))).OrElse("none"), lift(lib.None[mid.Level]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00269() string {
	other := time.Duration(time.Millisecond)
	b := mid.Boxed[time.Duration](3 * time.Second, func(time.Duration) time.Duration { return other }, lib.Ident[time.Duration])
	ps := mid.PairUp[time.Duration](3 * time.Second, time.Millisecond, 2 * time.Minute)
	lift := mid.Lift(func(v time.Duration) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[time.Duration](2 * time.Minute)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[time.Duration](3 * time.Second)).OrElse("none"), lift(lib.None[time.Duration]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00270() string {
	other := (*bytes.Buffer)(bufB)
	b := mid.Boxed[*bytes.Buffer](bufA, func(*bytes.Buffer) *bytes.Buffer { return other }, lib.Ident[*bytes.Buffer])
	ps := mid.PairUp[*bytes.Buffer](bufA, bufB, bufC)
	lift := mid.Lift(func(v *bytes.Buffer) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[*bytes.Buffer](bufC)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[*bytes.Buffer](bufA)).OrElse("none"), lift(lib.None[*bytes.Buffer]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00271() string {
	other := netip.Addr(ipB)
	b := mid.Boxed[netip.Addr](ipA, func(netip.Addr) netip.Addr { return other }, lib.Ident[netip.Addr])
	ps := mid.PairUp[netip.Addr](ipA, ipB, ipC)
	lift := mid.Lift(func(v netip.Addr) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[netip.Addr](ipC)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[netip.Addr](ipA)).OrElse("none"), lift(lib.None[netip.Addr]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00272() string {
	other := lib.Pair[int, string](lib.Pair[int, string]{1, "y"})
	b := mid.Boxed[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, func(lib.Pair[int, string]) lib.Pair[int, string] { return other }, lib.Ident[lib.Pair[int, string]])
	ps := mid.PairUp[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{})
	lift := mid.Lift(func(v lib.Pair[int, string]) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.Pair[int, string]](lib.Pair[int, string]{})
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"})).OrElse("none"), lift(lib.None[lib.Pair[int, string]]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00273() string {
	other := lib.Opt[Pt](lib.None[Pt]())
	b := mid.Boxed[lib.Opt[Pt]](lib.Some(Pt{3, 4}), func(lib.Opt[Pt]) lib.Opt[Pt] { return other }, lib.Ident[lib.Opt[Pt]])
	ps := mid.PairUp[lib.Opt[Pt]](lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{}))
	lift := mid.Lift(func(v lib.Opt[Pt]) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[lib.Opt[Pt]](lib.Some(Pt{}))
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[lib.Opt[Pt]](lib.Some(Pt{3, 4}))).OrElse("none"), lift(lib.None[lib.Opt[Pt]]()).OrElse("none"), p.First, p.Second.Get(), err)
}

func u00274() string {
	type L []int
	type M map[string]int
	s := L{3, 1}
	c := lib.Clone(s)
	c[0] = 2
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": 3, "j": 1}
	other := int(1)
	var f lib.Fn[int] = func(int) int { return other }
	g := lib.Fn[int](lib.Ident[int]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(3), g(2))
}

func u00275() string {
	type L []string
	type M map[string]string
	s := L{"b", "a"}
	c := lib.Clone(s)
	c[0] = "c"
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": "b", "j": "a"}
	other := string("a")
	var f lib.Fn[string] = func(string) string { return other }
	g := lib.Fn[string](lib.Ident[string]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()("b"), g("c"))
}

func u00276() string {
	type L []MyInt
	type M map[string]MyInt
	s := L{MyInt(3), MyInt(1)}
	c := lib.Clone(s)
	c[0] = MyInt(2)
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": MyInt(3), "j": MyInt(1)}
	other := MyInt(MyInt(1))
	var f lib.Fn[MyInt] = func(MyInt) MyInt { return other }
	g := lib.Fn[MyInt](lib.Ident[MyInt]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(MyInt(3)), g(MyInt(2)))
}

func u00277() string {
	type L []Pt
	type M map[string]Pt
	s := L{Pt{3, 4}, Pt{1, 2}}
	c := lib.Clone(s)
	c[0] = Pt{5, 6}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": Pt{3, 4}, "j": Pt{1, 2}}
	other := Pt(Pt{1, 2})
	var f lib.Fn[Pt] = func(Pt) Pt { return other }
	g := lib.Fn[Pt](lib.Ident[Pt]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(Pt{3, 4}), g(Pt{5, 6}))
}

func u00278() string {
	type L []Arr
	type M map[string]Arr
	s := L{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}}
	c := lib.Clone(s)
	c[0] = Arr{n: 3}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": Arr{[2]int{3, 4}, 1}, "j": Arr{[2]int{1, 2}, 2}}
	other := Arr(Arr{[2]int{1, 2}, 2})
	var f lib.Fn[Arr] = func(Arr) Arr { return other }
	g := lib.Fn[Arr](lib.Ident[Arr]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(Arr{[2]int{3, 4}, 1}), g(Arr{n: 3}))
}

func u00279() string {
	type L []*Pt
	type M map[string]*Pt
	s := L{pa, pb}
	c := lib.Clone(s)
	c[0] = pc
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": pa, "j": pb}
	other := (*Pt)(pb)
	var f lib.Fn[*Pt] = func(*Pt) *Pt { return other }
	g := lib.Fn[*Pt](lib.Ident[*Pt]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(pa), g(pc))
}

func u00280() string {
	type L []Op
	type M map[string]Op
	s := L{opA, opB}
	c := lib.Clone(s)
	c[0] = opC
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": opA, "j": opB}
	other := Op(opB)
	var f lib.Fn[Op] = func(Op) Op { return other }
	g := lib.Fn[Op](lib.Ident[Op]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(opA), g(opC))
}

func u00281() string {
	type L []Own
	type M map[string]Own
	s := L{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}}
	c := lib.Clone(s)
	c[0] = Own{Rank: 2}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": Own{lib.Base{Name: "a"}, 3}, "j": Own{lib.Base{Name: "b"}, 1}}
	other := Own(Own{lib.Base{Name: "b"}, 1})
	var f lib.Fn[Own] = func(Own) Own { return other }
	g := lib.Fn[Own](lib.Ident[Own]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(Own{lib.Base{Name: "a"}, 3}), g(Own{Rank: 2}))
}

func u00282() string {
	type L []*Own
	type M map[string]*Own
	s := L{oa, ob}
	c := lib.Clone(s)
	c[0] = oc
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": oa, "j": ob}
	other := (*Own)(ob)
	var f lib.Fn[*Own] = func(*Own) *Own { return other }
	g := lib.Fn[*Own](lib.Ident[*Own]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(oa), g(oc))
}

func u00283() string {
	type L []lib.ID
	type M map[string]lib.ID
	s := L{lib.ID(3), lib.ID(11)}
	c := lib.Clone(s)
	c[0] = lib.ID(2)
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": lib.ID(3), "j": lib.ID(11)}
	other := lib.ID(lib.ID(11))
	var f lib.Fn[lib.ID] = func(lib.ID) lib.ID { return other }
	g := lib.Fn[lib.ID](lib.Ident[lib.ID]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(lib.ID(3)), g(lib.ID(2)))
}

func u00284() string {
	type L []lib.Point
	type M map[string]lib.Point
	s := L{lib.Point{3, 4}, lib.Point{1, 2}}
	c := lib.Clone(s)
	c[0] = lib.Point{}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": lib.Point{3, 4}, "j": lib.Point{1, 2}}
	other := lib.Point(lib.Point{1, 2})
	var f lib.Fn[lib.Point] = func(lib.Point) lib.Point { return other }
	g := lib.Fn[lib.Point](lib.Ident[lib.Point]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(lib.Point{3, 4}), g(lib.Point{}))
}

func u00285() string {
	type L []lib.Grid
	type M map[string]lib.Grid
	s := L{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}}
	c := lib.Clone(s)
	c[0] = lib.Grid{N: 3}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": lib.Grid{Cells: [2]int{3, 4}, N: 1}, "j": lib.Grid{Cells: [2]int{1, 2}}}
	other := lib.Grid(lib.Grid{Cells: [2]int{1, 2}})
	var f lib.Fn[lib.Grid] = func(lib.Grid) lib.Grid { return other }
	g := lib.Fn[lib.Grid](lib.Ident[lib.Grid]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(lib.Grid{Cells: [2]int{3, 4}, N: 1}), g(lib.Grid{N: 3}))
}

func u00286() string {
	type L []*lib.Base
	type M map[string]*lib.Base
	s := L{ba, bb}
	c := lib.Clone(s)
	c[0] = bc
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": ba, "j": bb}
	other := (*lib.Base)(bb)
	var f lib.Fn[*lib.Base] = func(*lib.Base) *lib.Base { return other }
	g := lib.Fn[*lib.Base](lib.Ident[*lib.Base]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(ba), g(bc))
}

func u00287() string {
	type L []lib.Handler
	type M map[string]lib.Handler
	s := L{hA, hB}
	c := lib.Clone(s)
	c[0] = hC
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": hA, "j": hB}
	other := lib.Handler(hB)
	var f lib.Fn[lib.Handler] = func(lib.Handler) lib.Handler { return other }
	g := lib.Fn[lib.Handler](lib.Ident[lib.Handler]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(hA), g(hC))
}

func u00288() string {
	type L []mid.Rec
	type M map[string]mid.Rec
	s := L{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}}
	c := lib.Clone(s)
	c[0] = mid.Rec{Base: lib.Base{Name: "t"}}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, "j": mid.Rec{Code: 1}}
	other := mid.Rec(mid.Rec{Code: 1})
	var f lib.Fn[mid.Rec] = func(mid.Rec) mid.Rec { return other }
	g := lib.Fn[mid.Rec](lib.Ident[mid.Rec]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), g(mid.Rec{Base: lib.Base{Name: "t"}}))
}

func u00289() string {
	type L []mid.Level
	type M map[string]mid.Level
	s := L{mid.Level(3), mid.Level(1)}
	c := lib.Clone(s)
	c[0] = mid.Level(2)
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": mid.Level(3), "j": mid.Level(1)}
	other := mid.Level(mid.Level(1))
	var f lib.Fn[mid.Level] = func(mid.Level) mid.Level { return other }
	g := lib.Fn[mid.Level](lib.Ident[mid.Level]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(mid.Level(3)), g(mid.Level(2)))
}

func u00290() string {
	type L []time.Duration
	type M map[string]time.Duration
	s := L{3 * time.Second, time.Millisecond}
	c := lib.Clone(s)
	c[0] = 2 * time.Minute
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": 3 * time.Second, "j": time.Millisecond}
	other := time.Duration(time.Millisecond)
	var f lib.Fn[time.Duration] = func(time.Duration) time.Duration { return other }
	g := lib.Fn[time.Duration](lib.Ident[time.Duration]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(3 * time.Second), g(2 * time.Minute))
}

func u00291() string {
	type L []*bytes.Buffer
	type M map[string]*bytes.Buffer
	s := L{bufA, bufB}
	c := lib.Clone(s)
	c[0] = bufC
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": bufA, "j": bufB}
	other := (*bytes.Buffer)(bufB)
	var f lib.Fn[*bytes.Buffer] = func(*bytes.Buffer) *bytes.Buffer { return other }
	g := lib.Fn[*bytes.Buffer](lib.Ident[*bytes.Buffer]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(bufA), g(bufC))
}

func u00292() string {
	type L []netip.Addr
	type M map[string]netip.Addr
	s := L{ipA, ipB}
	c := lib.Clone(s)
	c[0] = ipC
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": ipA, "j": ipB}
	other := netip.Addr(ipB)
	var f lib.Fn[netip.Addr] = func(netip.Addr) netip.Addr { return other }
	g := lib.Fn[netip.Addr](lib.Ident[netip.Addr]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(ipA), g(ipC))
}

func u00293() string {
	type L []lib.Pair[int, string]
	type M map[string]lib.Pair[int, string]
	s := L{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}}
	c := lib.Clone(s)
	c[0] = lib.Pair[int, string]{}
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": lib.Pair[int, string]{3, "x"}, "j": lib.Pair[int, string]{1, "y"}}
	other := lib.Pair[int, string](lib.Pair[int, string]{1, "y"})
	var f lib.Fn[lib.Pair[int, string]] = func(lib.Pair[int, string]) lib.Pair[int, string] { return other }
	g := lib.Fn[lib.Pair[int, string]](lib.Ident[lib.Pair[int, string]]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(lib.Pair[int, string]{3, "x"}), g(lib.Pair[int, string]{}))
}

func u00294() string {
	type L []lib.Opt[Pt]
	type M map[string]lib.Opt[Pt]
	s := L{lib.Some(Pt{3, 4}), lib.None[Pt]()}
	c := lib.Clone(s)
	c[0] = lib.Some(Pt{})
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": lib.Some(Pt{3, 4}), "j": lib.None[Pt]()}
	other := lib.Opt[Pt](lib.None[Pt]())
	var f lib.Fn[lib.Opt[Pt]] = func(lib.Opt[Pt]) lib.Opt[Pt] { return other }
	g := lib.Fn[lib.Opt[Pt]](lib.Ident[lib.Opt[Pt]]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()(lib.Some(Pt{3, 4})), g(lib.Some(Pt{})))
}

func u00295() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[int, int]{}, &lib.Stack[int]{}, lib.Opt[int]{}, lib.Fn[int](nil), lib.NewBox[int](3), lib.NewTable[string, int](), Shelf[int]{}, &mid.Queue[int]{}, lib.From[int](), lib.NewContainer[int](true))
}

func u00296() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[string, int]{}, &lib.Stack[string]{}, lib.Opt[string]{}, lib.Fn[string](nil), lib.NewBox[string]("b"), lib.NewTable[string, string](), Shelf[string]{}, &mid.Queue[string]{}, lib.From[string](), lib.NewContainer[string](true))
}

func u00297() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[MyInt, int]{}, &lib.Stack[MyInt]{}, lib.Opt[MyInt]{}, lib.Fn[MyInt](nil), lib.NewBox[MyInt](MyInt(3)), lib.NewTable[string, MyInt](), Shelf[MyInt]{}, &mid.Queue[MyInt]{}, lib.From[MyInt](), lib.NewContainer[MyInt](true))
}

func u00298() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[Pt, int]{}, &lib.Stack[Pt]{}, lib.Opt[Pt]{}, lib.Fn[Pt](nil), lib.NewBox[Pt](Pt{3, 4}), lib.NewTable[string, Pt](), Shelf[Pt]{}, &mid.Queue[Pt]{}, lib.From[Pt](), lib.NewContainer[Pt](true))
}

func u00299() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[Arr, int]{}, &lib.Stack[Arr]{}, lib.Opt[Arr]{}, lib.Fn[Arr](nil), lib.NewBox[Arr](Arr{[2]int{3, 4}, 1}), lib.NewTable[string, Arr](), Shelf[Arr]{}, &mid.Queue[Arr]{}, lib.From[Arr](), lib.NewContainer[Arr](true))
}

func u00300() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[*Pt, int]{}, &lib.Stack[*Pt]{}, lib.Opt[*Pt]{}, lib.Fn[*Pt](nil), lib.NewBox[*Pt](pa), lib.NewTable[string, *Pt](), Shelf[*Pt]{}, &mid.Queue[*Pt]{}, lib.From[*Pt](), lib.NewContainer[*Pt](true))
}

func u00301() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[Op, int]{}, &lib.Stack[Op]{}, lib.Opt[Op]{}, lib.Fn[Op](nil), lib.NewBox[Op](opA), lib.NewTable[string, Op](), Shelf[Op]{}, &mid.Queue[Op]{}, lib.From[Op](), lib.NewContainer[Op](true))
}

func u00302() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[Own, int]{}, &lib.Stack[Own]{}, lib.Opt[Own]{}, lib.Fn[Own](nil), lib.NewBox[Own](Own{lib.Base{Name: "a"}, 3}), lib.NewTable[string, Own](), Shelf[Own]{}, &mid.Queue[Own]{}, lib.From[Own](), lib.NewContainer[Own](true))
}

func u00303() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[*Own, int]{}, &lib.Stack[*Own]{}, lib.Opt[*Own]{}, lib.Fn[*Own](nil), lib.NewBox[*Own](oa), lib.NewTable[string, *Own](), Shelf[*Own]{}, &mid.Queue[*Own]{}, lib.From[*Own](), lib.NewContainer[*Own](true))
}

func u00304() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.ID, int]{}, &lib.Stack[lib.ID]{}, lib.Opt[lib.ID]{}, lib.Fn[lib.ID](nil), lib.NewBox[lib.ID](lib.ID(3)), lib.NewTable[string, lib.ID](), Shelf[lib.ID]{}, &mid.Queue[lib.ID]{}, lib.From[lib.ID](), lib.NewContainer[lib.ID](true))
}

func u00305() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.Point, int]{}, &lib.Stack[lib.Point]{}, lib.Opt[lib.Point]{}, lib.Fn[lib.Point](nil), lib.NewBox[lib.Point](lib.Point{3, 4}), lib.NewTable[string, lib.Point](), Shelf[lib.Point]{}, &mid.Queue[lib.Point]{}, lib.From[lib.Point](), lib.NewContainer[lib.Point](true))
}

func u00306() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.Grid, int]{}, &lib.Stack[lib.Grid]{}, lib.Opt[lib.Grid]{}, lib.Fn[lib.Grid](nil), lib.NewBox[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.NewTable[string, lib.Grid](), Shelf[lib.Grid]{}, &mid.Queue[lib.Grid]{}, lib.From[lib.Grid](), lib.NewContainer[lib.Grid](true))
}

func u00307() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[*lib.Base, int]{}, &lib.Stack[*lib.Base]{}, lib.Opt[*lib.Base]{}, lib.Fn[*lib.Base](nil), lib.NewBox[*lib.Base](ba), lib.NewTable[string, *lib.Base](), Shelf[*lib.Base]{}, &mid.Queue[*lib.Base]{}, lib.From[*lib.Base](), lib.NewContainer[*lib.Base](true))
}

func u00308() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.Handler, int]{}, &lib.Stack[lib.Handler]{}, lib.Opt[lib.Handler]{}, lib.Fn[lib.Handler](nil), lib.NewBox[lib.Handler](hA), lib.NewTable[string, lib.Handler](), Shelf[lib.Handler]{}, &mid.Queue[lib.Handler]{}, lib.From[lib.Handler](), lib.NewContainer[lib.Handler](true))
}

func u00309() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[mid.Rec, int]{}, &lib.Stack[mid.Rec]{}, lib.Opt[mid.Rec]{}, lib.Fn[mid.Rec](nil), lib.NewBox[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.NewTable[string, mid.Rec](), Shelf[mid.Rec]{}, &mid.Queue[mid.Rec]{}, lib.From[mid.Rec](), lib.NewContainer[mid.Rec](true))
}

func u00310() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[mid.Level, int]{}, &lib.Stack[mid.Level]{}, lib.Opt[mid.Level]{}, lib.Fn[mid.Level](nil), lib.NewBox[mid.Level](mid.Level(3)), lib.NewTable[string, mid.Level](), Shelf[mid.Level]{}, &mid.Queue[mid.Level]{}, lib.From[mid.Level](), lib.NewContainer[mid.Level](true))
}

func u00311() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[time.Duration, int]{}, &lib.Stack[time.Duration]{}, lib.Opt[time.Duration]{}, lib.Fn[time.Duration](nil), lib.NewBox[time.Duration](3 * time.Second), lib.NewTable[string, time.Duration](), Shelf[time.Duration]{}, &mid.Queue[time.Duration]{}, lib.From[time.Duration](), lib.NewContainer[time.Duration](true))
}

func u00312() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[*bytes.Buffer, int]{}, &lib.Stack[*bytes.Buffer]{}, lib.Opt[*bytes.Buffer]{}, lib.Fn[*bytes.Buffer](nil), lib.NewBox[*bytes.Buffer](bufA), lib.NewTable[string, *bytes.Buffer](), Shelf[*bytes.Buffer]{}, &mid.Queue[*bytes.Buffer]{}, lib.From[*bytes.Buffer](), lib.NewContainer[*bytes.Buffer](true))
}

func u00313() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[netip.Addr, int]{}, &lib.Stack[netip.Addr]{}, lib.Opt[netip.Addr]{}, lib.Fn[netip.Addr](nil), lib.NewBox[netip.Addr](ipA), lib.NewTable[string, netip.Addr](), Shelf[netip.Addr]{}, &mid.Queue[netip.Addr]{}, lib.From[netip.Addr](), lib.NewContainer[netip.Addr](true))
}

func u00314() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.Pair[int, string], int]{}, &lib.Stack[lib.Pair[int, string]]{}, lib.Opt[lib.Pair[int, string]]{}, lib.Fn[lib.Pair[int, string]](nil), lib.NewBox[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), lib.NewTable[string, lib.Pair[int, string]](), Shelf[lib.Pair[int, string]]{}, &mid.Queue[lib.Pair[int, string]]{}, lib.From[lib.Pair[int, string]](), lib.NewContainer[lib.Pair[int, string]](true))
}

func u00315() string {
	return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[lib.Opt[Pt], int]{}, &lib.Stack[lib.Opt[Pt]]{}, lib.Opt[lib.Opt[Pt]]{}, lib.Fn[lib.Opt[Pt]](nil), lib.NewBox[lib.Opt[Pt]](lib.Some(Pt{3, 4})), lib.NewTable[string, lib.Opt[Pt]](), Shelf[lib.Opt[Pt]]{}, &mid.Queue[lib.Opt[Pt]]{}, lib.From[lib.Opt[Pt]](), lib.NewContainer[lib.Opt[Pt]](true))
}

func u00316() string {
	t := lib.NewTable[string, lib.Opt[int]]()
	t.Put("s", lib.Some[int](3))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[int, int]]
	st.Push(lib.PairOf[int, int](1, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[int](2))
	l := &lib.List[*lib.Box[int]]{}
	l.Push(boxOf[int](1, 3))
	return fmt.Sprint(got.OrElse(1), miss.OrElse(2), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00317() string {
	t := lib.NewTable[string, lib.Opt[string]]()
	t.Put("s", lib.Some[string]("b"))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[string, int]]
	st.Push(lib.PairOf[string, int]("a", 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[string]("c"))
	l := &lib.List[*lib.Box[string]]{}
	l.Push(boxOf[string]("a", "b"))
	return fmt.Sprint(got.OrElse("a"), miss.OrElse("c"), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00318() string {
	t := lib.NewTable[string, lib.Opt[MyInt]]()
	t.Put("s", lib.Some[MyInt](MyInt(3)))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[MyInt, int]]
	st.Push(lib.PairOf[MyInt, int](MyInt(1), 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[MyInt](MyInt(2)))
	l := &lib.List[*lib.Box[MyInt]]{}
	l.Push(boxOf[MyInt](MyInt(1), MyInt(3)))
	return fmt.Sprint(got.OrElse(MyInt(1)), miss.OrElse(MyInt(2)), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00319() string {
	t := lib.NewTable[string, lib.Opt[Pt]]()
	t.Put("s", lib.Some[Pt](Pt{3, 4}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[Pt, int]]
	st.Push(lib.PairOf[Pt, int](Pt{1, 2}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[Pt](Pt{5, 6}))
	l := &lib.List[*lib.Box[Pt]]{}
	l.Push(boxOf[Pt](Pt{1, 2}, Pt{3, 4}))
	return fmt.Sprint(got.OrElse(Pt{1, 2}), miss.OrElse(Pt{5, 6}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00320() string {
	t := lib.NewTable[string, lib.Opt[Arr]]()
	t.Put("s", lib.Some[Arr](Arr{[2]int{3, 4}, 1}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[Arr, int]]
	st.Push(lib.PairOf[Arr, int](Arr{[2]int{1, 2}, 2}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[Arr](Arr{n: 3}))
	l := &lib.List[*lib.Box[Arr]]{}
	l.Push(boxOf[Arr](Arr{[2]int{1, 2}, 2}, Arr{[2]int{3, 4}, 1}))
	return fmt.Sprint(got.OrElse(Arr{[2]int{1, 2}, 2}), miss.OrElse(Arr{n: 3}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00321() string {
	t := lib.NewTable[string, lib.Opt[*Pt]]()
	t.Put("s", lib.Some[*Pt](pa))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[*Pt, int]]
	st.Push(lib.PairOf[*Pt, int](pb, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[*Pt](pc))
	l := &lib.List[*lib.Box[*Pt]]{}
	l.Push(boxOf[*Pt](pb, pa))
	return fmt.Sprint(got.OrElse(pb), miss.OrElse(pc), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00322() string {
	t := lib.NewTable[string, lib.Opt[Op]]()
	t.Put("s", lib.Some[Op](opA))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[Op, int]]
	st.Push(lib.PairOf[Op, int](opB, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[Op](opC))
	l := &lib.List[*lib.Box[Op]]{}
	l.Push(boxOf[Op](opB, opA))
	return fmt.Sprint(got.OrElse(opB), miss.OrElse(opC), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00323() string {
	t := lib.NewTable[string, lib.Opt[Own]]()
	t.Put("s", lib.Some[Own](Own{lib.Base{Name: "a"}, 3}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[Own, int]]
	st.Push(lib.PairOf[Own, int](Own{lib.Base{Name: "b"}, 1}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[Own](Own{Rank: 2}))
	l := &lib.List[*lib.Box[Own]]{}
	l.Push(boxOf[Own](Own{lib.Base{Name: "b"}, 1}, Own{lib.Base{Name: "a"}, 3}))
	return fmt.Sprint(got.OrElse(Own{lib.Base{Name: "b"}, 1}), miss.OrElse(Own{Rank: 2}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00324() string {
	t := lib.NewTable[string, lib.Opt[*Own]]()
	t.Put("s", lib.Some[*Own](oa))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[*Own, int]]
	st.Push(lib.PairOf[*Own, int](ob, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[*Own](oc))
	l := &lib.List[*lib.Box[*Own]]{}
	l.Push(boxOf[*Own](ob, oa))
	return fmt.Sprint(got.OrElse(ob), miss.OrElse(oc), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00325() string {
	t := lib.NewTable[string, lib.Opt[lib.ID]]()
	t.Put("s", lib.Some[lib.ID](lib.ID(3)))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.ID, int]]
	st.Push(lib.PairOf[lib.ID, int](lib.ID(11), 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.ID](lib.ID(2)))
	l := &lib.List[*lib.Box[lib.ID]]{}
	l.Push(boxOf[lib.ID](lib.ID(11), lib.ID(3)))
	return fmt.Sprint(got.OrElse(lib.ID(11)), miss.OrElse(lib.ID(2)), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00326() string {
	t := lib.NewTable[string, lib.Opt[lib.Point]]()
	t.Put("s", lib.Some[lib.Point](lib.Point{3, 4}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.Point, int]]
	st.Push(lib.PairOf[lib.Point, int](lib.Point{1, 2}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.Point](lib.Point{}))
	l := &lib.List[*lib.Box[lib.Point]]{}
	l.Push(boxOf[lib.Point](lib.Point{1, 2}, lib.Point{3, 4}))
	return fmt.Sprint(got.OrElse(lib.Point{1, 2}), miss.OrElse(lib.Point{}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00327() string {
	t := lib.NewTable[string, lib.Opt[lib.Grid]]()
	t.Put("s", lib.Some[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.Grid, int]]
	st.Push(lib.PairOf[lib.Grid, int](lib.Grid{Cells: [2]int{1, 2}}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.Grid](lib.Grid{N: 3}))
	l := &lib.List[*lib.Box[lib.Grid]]{}
	l.Push(boxOf[lib.Grid](lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{Cells: [2]int{3, 4}, N: 1}))
	return fmt.Sprint(got.OrElse(lib.Grid{Cells: [2]int{1, 2}}), miss.OrElse(lib.Grid{N: 3}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00328() string {
	t := lib.NewTable[string, lib.Opt[*lib.Base]]()
	t.Put("s", lib.Some[*lib.Base](ba))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[*lib.Base, int]]
	st.Push(lib.PairOf[*lib.Base, int](bb, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[*lib.Base](bc))
	l := &lib.List[*lib.Box[*lib.Base]]{}
	l.Push(boxOf[*lib.Base](bb, ba))
	return fmt.Sprint(got.OrElse(bb), miss.OrElse(bc), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00329() string {
	t := lib.NewTable[string, lib.Opt[lib.Handler]]()
	t.Put("s", lib.Some[lib.Handler](hA))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.Handler, int]]
	st.Push(lib.PairOf[lib.Handler, int](hB, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.Handler](hC))
	l := &lib.List[*lib.Box[lib.Handler]]{}
	l.Push(boxOf[lib.Handler](hB, hA))
	return fmt.Sprint(got.OrElse(hB), miss.OrElse(hC), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00330() string {
	t := lib.NewTable[string, lib.Opt[mid.Rec]]()
	t.Put("s", lib.Some[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[mid.Rec, int]]
	st.Push(lib.PairOf[mid.Rec, int](mid.Rec{Code: 1}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[mid.Rec](mid.Rec{Base: lib.Base{Name: "t"}}))
	l := &lib.List[*lib.Box[mid.Rec]]{}
	l.Push(boxOf[mid.Rec](mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}))
	return fmt.Sprint(got.OrElse(mid.Rec{Code: 1}), miss.OrElse(mid.Rec{Base: lib.Base{Name: "t"}}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00331() string {
	t := lib.NewTable[string, lib.Opt[mid.Level]]()
	t.Put("s", lib.Some[mid.Level](mid.Level(3)))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[mid.Level, int]]
	st.Push(lib.PairOf[mid.Level, int](mid.Level(1), 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[mid.Level](mid.Level(2)))
	l := &lib.List[*lib.Box[mid.Level]]{}
	l.Push(boxOf[mid.Level](mid.Level(1), mid.Level(3)))
	return fmt.Sprint(got.OrElse(mid.Level(1)), miss.OrElse(mid.Level(2)), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00332() string {
	t := lib.NewTable[string, lib.Opt[time.Duration]]()
	t.Put("s", lib.Some[time.Duration](3 * time.Second))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[time.Duration, int]]
	st.Push(lib.PairOf[time.Duration, int](time.Millisecond, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[time.Duration](2 * time.Minute))
	l := &lib.List[*lib.Box[time.Duration]]{}
	l.Push(boxOf[time.Duration](time.Millisecond, 3 * time.Second))
	return fmt.Sprint(got.OrElse(time.Millisecond), miss.OrElse(2 * time.Minute), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00333() string {
	t := lib.NewTable[string, lib.Opt[*bytes.Buffer]]()
	t.Put("s", lib.Some[*bytes.Buffer](bufA))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[*bytes.Buffer, int]]
	st.Push(lib.PairOf[*bytes.Buffer, int](bufB, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[*bytes.Buffer](bufC))
	l := &lib.List[*lib.Box[*bytes.Buffer]]{}
	l.Push(boxOf[*bytes.Buffer](bufB, bufA))
	return fmt.Sprint(got.OrElse(bufB), miss.OrElse(bufC), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00334() string {
	t := lib.NewTable[string, lib.Opt[netip.Addr]]()
	t.Put("s", lib.Some[netip.Addr](ipA))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[netip.Addr, int]]
	st.Push(lib.PairOf[netip.Addr, int](ipB, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[netip.Addr](ipC))
	l := &lib.List[*lib.Box[netip.Addr]]{}
	l.Push(boxOf[netip.Addr](ipB, ipA))
	return fmt.Sprint(got.OrElse(ipB), miss.OrElse(ipC), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00335() string {
	t := lib.NewTable[string, lib.Opt[lib.Pair[int, string]]]()
	t.Put("s", lib.Some[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.Pair[int, string], int]]
	st.Push(lib.PairOf[lib.Pair[int, string], int](lib.Pair[int, string]{1, "y"}, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.Pair[int, string]](lib.Pair[int, string]{}))
	l := &lib.List[*lib.Box[lib.Pair[int, string]]]{}
	l.Push(boxOf[lib.Pair[int, string]](lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{3, "x"}))
	return fmt.Sprint(got.OrElse(lib.Pair[int, string]{1, "y"}), miss.OrElse(lib.Pair[int, string]{}), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00336() string {
	t := lib.NewTable[string, lib.Opt[lib.Opt[Pt]]]()
	t.Put("s", lib.Some[lib.Opt[Pt]](lib.Some(Pt{3, 4})))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[lib.Opt[Pt], int]]
	st.Push(lib.PairOf[lib.Opt[Pt], int](lib.None[Pt](), 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[lib.Opt[Pt]](lib.Some(Pt{})))
	l := &lib.List[*lib.Box[lib.Opt[Pt]]]{}
	l.Push(boxOf[lib.Opt[Pt]](lib.None[Pt](), lib.Some(Pt{3, 4})))
	return fmt.Sprint(got.OrElse(lib.None[Pt]()), miss.OrElse(lib.Some(Pt{})), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())
}

func u00337() string {
	xs := []int{3, 1, 2, 3}
	s := lib.Set[int]{}
	a1, a2 := s.Add(3), s.Add(3)
	d := lib.Dict[int, int]{3: 1}
	d[1]++
	g := lib.Group(xs, func(v int) bool { return v == int(3) })
	p, q := lib.PairOf[int, int](3, 1), lib.PairOf[int, int](3, 1)
	t := lib.NewTable[int, string]()
	t.Put(3, "a")
	t.Put(1, "b")
	t.Put(3, "again")
	return fmt.Sprint(lib.Equal[int](3, 3), lib.Equal[int](3, 1), lib.Index(xs, int(2)), len(lib.Uniq(xs...)), lib.IsZero[int](3), lib.IsZero(lib.Zero[int]()), a1, a2, s.Has(1), d.Has(3), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[int](3) == lib.Some[int](3), len(t.Keys()), t.Or(2, "def"))
}

func u00338() string {
	xs := []string{"b", "a", "c", "b"}
	s := lib.Set[string]{}
	a1, a2 := s.Add("b"), s.Add("b")
	d := lib.Dict[string, int]{"b": 1}
	d["a"]++
	g := lib.Group(xs, func(v string) bool { return v == string("b") })
	p, q := lib.PairOf[string, int]("b", 1), lib.PairOf[string, int]("b", 1)
	t := lib.NewTable[string, string]()
	t.Put("b", "a")
	t.Put("a", "b")
	t.Put("b", "again")
	return fmt.Sprint(lib.Equal[string]("b", "b"), lib.Equal[string]("b", "a"), lib.Index(xs, string("c")), len(lib.Uniq(xs...)), lib.IsZero[string]("b"), lib.IsZero(lib.Zero[string]()), a1, a2, s.Has("a"), d.Has("b"), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[string]("b") == lib.Some[string]("b"), len(t.Keys()), t.Or("c", "def"))
}

func u00339() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2), MyInt(3)}
	s := lib.Set[MyInt]{}
	a1, a2 := s.Add(MyInt(3)), s.Add(MyInt(3))
	d := lib.Dict[MyInt, int]{MyInt(3): 1}
	d[MyInt(1)]++
	g := lib.Group(xs, func(v MyInt) bool { return v == MyInt(MyInt(3)) })
	p, q := lib.PairOf[MyInt, int](MyInt(3), 1), lib.PairOf[MyInt, int](MyInt(3), 1)
	t := lib.NewTable[MyInt, string]()
	t.Put(MyInt(3), "a")
	t.Put(MyInt(1), "b")
	t.Put(MyInt(3), "again")
	return fmt.Sprint(lib.Equal[MyInt](MyInt(3), MyInt(3)), lib.Equal[MyInt](MyInt(3), MyInt(1)), lib.Index(xs, MyInt(MyInt(2))), len(lib.Uniq(xs...)), lib.IsZero[MyInt](MyInt(3)), lib.IsZero(lib.Zero[MyInt]()), a1, a2, s.Has(MyInt(1)), d.Has(MyInt(3)), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[MyInt](MyInt(3)) == lib.Some[MyInt](MyInt(3)), len(t.Keys()), t.Or(MyInt(2), "def"))
}

func u00340() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}, Pt{3, 4}}
	s := lib.Set[Pt]{}
	a1, a2 := s.Add(Pt{3, 4}), s.Add(Pt{3, 4})
	d := lib.Dict[Pt, int]{Pt{3, 4}: 1}
	d[Pt{1, 2}]++
	g := lib.Group(xs, func(v Pt) bool { return v == Pt(Pt{3, 4}) })
	p, q := lib.PairOf[Pt, int](Pt{3, 4}, 1), lib.PairOf[Pt, int](Pt{3, 4}, 1)
	t := lib.NewTable[Pt, string]()
	t.Put(Pt{3, 4}, "a")
	t.Put(Pt{1, 2}, "b")
	t.Put(Pt{3, 4}, "again")
	return fmt.Sprint(lib.Equal[Pt](Pt{3, 4}, Pt{3, 4}), lib.Equal[Pt](Pt{3, 4}, Pt{1, 2}), lib.Index(xs, Pt(Pt{5, 6})), len(lib.Uniq(xs...)), lib.IsZero[Pt](Pt{3, 4}), lib.IsZero(lib.Zero[Pt]()), a1, a2, s.Has(Pt{1, 2}), d.Has(Pt{3, 4}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[Pt](Pt{3, 4}) == lib.Some[Pt](Pt{3, 4}), len(t.Keys()), t.Or(Pt{5, 6}, "def"))
}

func u00341() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}, Arr{[2]int{3, 4}, 1}}
	s := lib.Set[Arr]{}
	a1, a2 := s.Add(Arr{[2]int{3, 4}, 1}), s.Add(Arr{[2]int{3, 4}, 1})
	d := lib.Dict[Arr, int]{Arr{[2]int{3, 4}, 1}: 1}
	d[Arr{[2]int{1, 2}, 2}]++
	g := lib.Group(xs, func(v Arr) bool { return v == Arr(Arr{[2]int{3, 4}, 1}) })
	p, q := lib.PairOf[Arr, int](Arr{[2]int{3, 4}, 1}, 1), lib.PairOf[Arr, int](Arr{[2]int{3, 4}, 1}, 1)
	t := lib.NewTable[Arr, string]()
	t.Put(Arr{[2]int{3, 4}, 1}, "a")
	t.Put(Arr{[2]int{1, 2}, 2}, "b")
	t.Put(Arr{[2]int{3, 4}, 1}, "again")
	return fmt.Sprint(lib.Equal[Arr](Arr{[2]int{3, 4}, 1}, Arr{[2]int{3, 4}, 1}), lib.Equal[Arr](Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}), lib.Index(xs, Arr(Arr{n: 3})), len(lib.Uniq(xs...)), lib.IsZero[Arr](Arr{[2]int{3, 4}, 1}), lib.IsZero(lib.Zero[Arr]()), a1, a2, s.Has(Arr{[2]int{1, 2}, 2}), d.Has(Arr{[2]int{3, 4}, 1}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[Arr](Arr{[2]int{3, 4}, 1}) == lib.Some[Arr](Arr{[2]int{3, 4}, 1}), len(t.Keys()), t.Or(Arr{n: 3}, "def"))
}

func u00342() string {
	xs := []*Pt{pa, pb, pc, pa}
	s := lib.Set[*Pt]{}
	a1, a2 := s.Add(pa), s.Add(pa)
	d := lib.Dict[*Pt, int]{pa: 1}
	d[pb]++
	g := lib.Group(xs, func(v *Pt) bool { return v == (*Pt)(pa) })
	p, q := lib.PairOf[*Pt, int](pa, 1), lib.PairOf[*Pt, int](pa, 1)
	t := lib.NewTable[*Pt, string]()
	t.Put(pa, "a")
	t.Put(pb, "b")
	t.Put(pa, "again")
	return fmt.Sprint(lib.Equal[*Pt](pa, pa), lib.Equal[*Pt](pa, pb), lib.Index(xs, (*Pt)(pc)), len(lib.Uniq(xs...)), lib.IsZero[*Pt](pa), lib.IsZero(lib.Zero[*Pt]()), a1, a2, s.Has(pb), d.Has(pa), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[*Pt](pa) == lib.Some[*Pt](pa), len(t.Keys()), t.Or(pc, "def"))
}

func u00343() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}, Own{lib.Base{Name: "a"}, 3}}
	s := lib.Set[Own]{}
	a1, a2 := s.Add(Own{lib.Base{Name: "a"}, 3}), s.Add(Own{lib.Base{Name: "a"}, 3})
	d := lib.Dict[Own, int]{Own{lib.Base{Name: "a"}, 3}: 1}
	d[Own{lib.Base{Name: "b"}, 1}]++
	g := lib.Group(xs, func(v Own) bool { return v == Own(Own{lib.Base{Name: "a"}, 3}) })
	p, q := lib.PairOf[Own, int](Own{lib.Base{Name: "a"}, 3}, 1), lib.PairOf[Own, int](Own{lib.Base{Name: "a"}, 3}, 1)
	t := lib.NewTable[Own, string]()
	t.Put(Own{lib.Base{Name: "a"}, 3}, "a")
	t.Put(Own{lib.Base{Name: "b"}, 1}, "b")
	t.Put(Own{lib.Base{Name: "a"}, 3}, "again")
	return fmt.Sprint(lib.Equal[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "a"}, 3}), lib.Equal[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}), lib.Index(xs, Own(Own{Rank: 2})), len(lib.Uniq(xs...)), lib.IsZero[Own](Own{lib.Base{Name: "a"}, 3}), lib.IsZero(lib.Zero[Own]()), a1, a2, s.Has(Own{lib.Base{Name: "b"}, 1}), d.Has(Own{lib.Base{Name: "a"}, 3}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[Own](Own{lib.Base{Name: "a"}, 3}) == lib.Some[Own](Own{lib.Base{Name: "a"}, 3}), len(t.Keys()), t.Or(Own{Rank: 2}, "def"))
}

func u00344() string {
	xs := []*Own{oa, ob, oc, oa}
	s := lib.Set[*Own]{}
	a1, a2 := s.Add(oa), s.Add(oa)
	d := lib.Dict[*Own, int]{oa: 1}
	d[ob]++
	g := lib.Group(xs, func(v *Own) bool { return v == (*Own)(oa) })
	p, q := lib.PairOf[*Own, int](oa, 1), lib.PairOf[*Own, int](oa, 1)
	t := lib.NewTable[*Own, string]()
	t.Put(oa, "a")
	t.Put(ob, "b")
	t.Put(oa, "again")
	return fmt.Sprint(lib.Equal[*Own](oa, oa), lib.Equal[*Own](oa, ob), lib.Index(xs, (*Own)(oc)), len(lib.Uniq(xs...)), lib.IsZero[*Own](oa), lib.IsZero(lib.Zero[*Own]()), a1, a2, s.Has(ob), d.Has(oa), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[*Own](oa) == lib.Some[*Own](oa), len(t.Keys()), t.Or(oc, "def"))
}

func u00345() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2), lib.ID(3)}
	s := lib.Set[lib.ID]{}
	a1, a2 := s.Add(lib.ID(3)), s.Add(lib.ID(3))
	d := lib.Dict[lib.ID, int]{lib.ID(3): 1}
	d[lib.ID(11)]++
	g := lib.Group(xs, func(v lib.ID) bool { return v == lib.ID(lib.ID(3)) })
	p, q := lib.PairOf[lib.ID, int](lib.ID(3), 1), lib.PairOf[lib.ID, int](lib.ID(3), 1)
	t := lib.NewTable[lib.ID, string]()
	t.Put(lib.ID(3), "a")
	t.Put(lib.ID(11), "b")
	t.Put(lib.ID(3), "again")
	return fmt.Sprint(lib.Equal[lib.ID](lib.ID(3), lib.ID(3)), lib.Equal[lib.ID](lib.ID(3), lib.ID(11)), lib.Index(xs, lib.ID(lib.ID(2))), len(lib.Uniq(xs...)), lib.IsZero[lib.ID](lib.ID(3)), lib.IsZero(lib.Zero[lib.ID]()), a1, a2, s.Has(lib.ID(11)), d.Has(lib.ID(3)), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[lib.ID](lib.ID(3)) == lib.Some[lib.ID](lib.ID(3)), len(t.Keys()), t.Or(lib.ID(2), "def"))
}

func u00346() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}, lib.Point{3, 4}}
	s := lib.Set[lib.Point]{}
	a1, a2 := s.Add(lib.Point{3, 4}), s.Add(lib.Point{3, 4})
	d := lib.Dict[lib.Point, int]{lib.Point{3, 4}: 1}
	d[lib.Point{1, 2}]++
	g := lib.Group(xs, func(v lib.Point) bool { return v == lib.Point(lib.Point{3, 4}) })
	p, q := lib.PairOf[lib.Point, int](lib.Point{3, 4}, 1), lib.PairOf[lib.Point, int](lib.Point{3, 4}, 1)
	t := lib.NewTable[lib.Point, string]()
	t.Put(lib.Point{3, 4}, "a")
	t.Put(lib.Point{1, 2}, "b")
	t.Put(lib.Point{3, 4}, "again")
	return fmt.Sprint(lib.Equal[lib.Point](lib.Point{3, 4}, lib.Point{3, 4}), lib.Equal[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}), lib.Index(xs, lib.Point(lib.Point{})), len(lib.Uniq(xs...)), lib.IsZero[lib.Point](lib.Point{3, 4}), lib.IsZero(lib.Zero[lib.Point]()), a1, a2, s.Has(lib.Point{1, 2}), d.Has(lib.Point{3, 4}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[lib.Point](lib.Point{3, 4}) == lib.Some[lib.Point](lib.Point{3, 4}), len(t.Keys()), t.Or(lib.Point{}, "def"))
}

func u00347() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}, lib.Grid{Cells: [2]int{3, 4}, N: 1}}
	s := lib.Set[lib.Grid]{}
	a1, a2 := s.Add(lib.Grid{Cells: [2]int{3, 4}, N: 1}), s.Add(lib.Grid{Cells: [2]int{3, 4}, N: 1})
	d := lib.Dict[lib.Grid, int]{lib.Grid{Cells: [2]int{3, 4}, N: 1}: 1}
	d[lib.Grid{Cells: [2]int{1, 2}}]++
	g := lib.Group(xs, func(v lib.Grid) bool { return v == lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}) })
	p, q := lib.PairOf[lib.Grid, int](lib.Grid{Cells: [2]int{3, 4}, N: 1}, 1), lib.PairOf[lib.Grid, int](lib.Grid{Cells: [2]int{3, 4}, N: 1}, 1)
	t := lib.NewTable[lib.Grid, string]()
	t.Put(lib.Grid{Cells: [2]int{3, 4}, N: 1}, "a")
	t.Put(lib.Grid{Cells: [2]int{1, 2}}, "b")
	t.Put(lib.Grid{Cells: [2]int{3, 4}, N: 1}, "again")
	return fmt.Sprint(lib.Equal[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Equal[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}), lib.Index(xs, lib.Grid(lib.Grid{N: 3})), len(lib.Uniq(xs...)), lib.IsZero[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.IsZero(lib.Zero[lib.Grid]()), a1, a2, s.Has(lib.Grid{Cells: [2]int{1, 2}}), d.Has(lib.Grid{Cells: [2]int{3, 4}, N: 1}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}) == lib.Some[lib.Grid](lib.Grid{Cells: [2]int{3, 4}, N: 1}), len(t.Keys()), t.Or(lib.Grid{N: 3}, "def"))
}

func u00348() string {
	xs := []*lib.Base{ba, bb, bc, ba}
	s := lib.Set[*lib.Base]{}
	a1, a2 := s.Add(ba), s.Add(ba)
	d := lib.Dict[*lib.Base, int]{ba: 1}
	d[bb]++
	g := lib.Group(xs, func(v *lib.Base) bool { return v == (*lib.Base)(ba) })
	p, q := lib.PairOf[*lib.Base, int](ba, 1), lib.PairOf[*lib.Base, int](ba, 1)
	t := lib.NewTable[*lib.Base, string]()
	t.Put(ba, "a")
	t.Put(bb, "b")
	t.Put(ba, "again")
	return fmt.Sprint(lib.Equal[*lib.Base](ba, ba), lib.Equal[*lib.Base](ba, bb), lib.Index(xs, (*lib.Base)(bc)), len(lib.Uniq(xs...)), lib.IsZero[*lib.Base](ba), lib.IsZero(lib.Zero[*lib.Base]()), a1, a2, s.Has(bb), d.Has(ba), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[*lib.Base](ba) == lib.Some[*lib.Base](ba), len(t.Keys()), t.Or(bc, "def"))
}

func u00349() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}}
	s := lib.Set[mid.Rec]{}
	a1, a2 := s.Add(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), s.Add(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3})
	d := lib.Dict[mid.Rec, int]{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}: 1}
	d[mid.Rec{Code: 1}]++
	g := lib.Group(xs, func(v mid.Rec) bool { return v == mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}) })
	p, q := lib.PairOf[mid.Rec, int](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, 1), lib.PairOf[mid.Rec, int](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, 1)
	t := lib.NewTable[mid.Rec, string]()
	t.Put(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, "a")
	t.Put(mid.Rec{Code: 1}, "b")
	t.Put(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, "again")
	return fmt.Sprint(lib.Equal[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.Equal[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}), lib.Index(xs, mid.Rec(mid.Rec{Base: lib.Base{Name: "t"}})), len(lib.Uniq(xs...)), lib.IsZero[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.IsZero(lib.Zero[mid.Rec]()), a1, a2, s.Has(mid.Rec{Code: 1}), d.Has(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}) == lib.Some[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), len(t.Keys()), t.Or(mid.Rec{Base: lib.Base{Name: "t"}}, "def"))
}

func u00350() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2), mid.Level(3)}
	s := lib.Set[mid.Level]{}
	a1, a2 := s.Add(mid.Level(3)), s.Add(mid.Level(3))
	d := lib.Dict[mid.Level, int]{mid.Level(3): 1}
	d[mid.Level(1)]++
	g := lib.Group(xs, func(v mid.Level) bool { return v == mid.Level(mid.Level(3)) })
	p, q := lib.PairOf[mid.Level, int](mid.Level(3), 1), lib.PairOf[mid.Level, int](mid.Level(3), 1)
	t := lib.NewTable[mid.Level, string]()
	t.Put(mid.Level(3), "a")
	t.Put(mid.Level(1), "b")
	t.Put(mid.Level(3), "again")
	return fmt.Sprint(lib.Equal[mid.Level](mid.Level(3), mid.Level(3)), lib.Equal[mid.Level](mid.Level(3), mid.Level(1)), lib.Index(xs, mid.Level(mid.Level(2))), len(lib.Uniq(xs...)), lib.IsZero[mid.Level](mid.Level(3)), lib.IsZero(lib.Zero[mid.Level]()), a1, a2, s.Has(mid.Level(1)), d.Has(mid.Level(3)), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[mid.Level](mid.Level(3)) == lib.Some[mid.Level](mid.Level(3)), len(t.Keys()), t.Or(mid.Level(2), "def"))
}

func u00351() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute, 3 * time.Second}
	s := lib.Set[time.Duration]{}
	a1, a2 := s.Add(3 * time.Second), s.Add(3 * time.Second)
	d := lib.Dict[time.Duration, int]{3 * time.Second: 1}
	d[time.Millisecond]++
	g := lib.Group(xs, func(v time.Duration) bool { return v == time.Duration(3 * time.Second) })
	p, q := lib.PairOf[time.Duration, int](3 * time.Second, 1), lib.PairOf[time.Duration, int](3 * time.Second, 1)
	t := lib.NewTable[time.Duration, string]()
	t.Put(3 * time.Second, "a")
	t.Put(time.Millisecond, "b")
	t.Put(3 * time.Second, "again")
	return fmt.Sprint(lib.Equal[time.Duration](3 * time.Second, 3 * time.Second), lib.Equal[time.Duration](3 * time.Second, time.Millisecond), lib.Index(xs, time.Duration(2 * time.Minute)), len(lib.Uniq(xs...)), lib.IsZero[time.Duration](3 * time.Second), lib.IsZero(lib.Zero[time.Duration]()), a1, a2, s.Has(time.Millisecond), d.Has(3 * time.Second), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[time.Duration](3 * time.Second) == lib.Some[time.Duration](3 * time.Second), len(t.Keys()), t.Or(2 * time.Minute, "def"))
}

func u00352() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC, bufA}
	s := lib.Set[*bytes.Buffer]{}
	a1, a2 := s.Add(bufA), s.Add(bufA)
	d := lib.Dict[*bytes.Buffer, int]{bufA: 1}
	d[bufB]++
	g := lib.Group(xs, func(v *bytes.Buffer) bool { return v == (*bytes.Buffer)(bufA) })
	p, q := lib.PairOf[*bytes.Buffer, int](bufA, 1), lib.PairOf[*bytes.Buffer, int](bufA, 1)
	t := lib.NewTable[*bytes.Buffer, string]()
	t.Put(bufA, "a")
	t.Put(bufB, "b")
	t.Put(bufA, "again")
	return fmt.Sprint(lib.Equal[*bytes.Buffer](bufA, bufA), lib.Equal[*bytes.Buffer](bufA, bufB), lib.Index(xs, (*bytes.Buffer)(bufC)), len(lib.Uniq(xs...)), lib.IsZero[*bytes.Buffer](bufA), lib.IsZero(lib.Zero[*bytes.Buffer]()), a1, a2, s.Has(bufB), d.Has(bufA), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[*bytes.Buffer](bufA) == lib.Some[*bytes.Buffer](bufA), len(t.Keys()), t.Or(bufC, "def"))
}

func u00353() string {
	xs := []netip.Addr{ipA, ipB, ipC, ipA}
	s := lib.Set[netip.Addr]{}
	a1, a2 := s.Add(ipA), s.Add(ipA)
	d := lib.Dict[netip.Addr, int]{ipA: 1}
	d[ipB]++
	g := lib.Group(xs, func(v netip.Addr) bool { return v == netip.Addr(ipA) })
	p, q := lib.PairOf[netip.Addr, int](ipA, 1), lib.PairOf[netip.Addr, int](ipA, 1)
	t := lib.NewTable[netip.Addr, string]()
	t.Put(ipA, "a")
	t.Put(ipB, "b")
	t.Put(ipA, "again")
	return fmt.Sprint(lib.Equal[netip.Addr](ipA, ipA), lib.Equal[netip.Addr](ipA, ipB), lib.Index(xs, netip.Addr(ipC)), len(lib.Uniq(xs...)), lib.IsZero[netip.Addr](ipA), lib.IsZero(lib.Zero[netip.Addr]()), a1, a2, s.Has(ipB), d.Has(ipA), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[netip.Addr](ipA) == lib.Some[netip.Addr](ipA), len(t.Keys()), t.Or(ipC, "def"))
}

func u00354() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}, lib.Pair[int, string]{3, "x"}}
	s := lib.Set[lib.Pair[int, string]]{}
	a1, a2 := s.Add(lib.Pair[int, string]{3, "x"}), s.Add(lib.Pair[int, string]{3, "x"})
	d := lib.Dict[lib.Pair[int, string], int]{lib.Pair[int, string]{3, "x"}: 1}
	d[lib.Pair[int, string]{1, "y"}]++
	g := lib.Group(xs, func(v lib.Pair[int, string]) bool { return v == lib.Pair[int, string](lib.Pair[int, string]{3, "x"}) })
	p, q := lib.PairOf[lib.Pair[int, string], int](lib.Pair[int, string]{3, "x"}, 1), lib.PairOf[lib.Pair[int, string], int](lib.Pair[int, string]{3, "x"}, 1)
	t := lib.NewTable[lib.Pair[int, string], string]()
	t.Put(lib.Pair[int, string]{3, "x"}, "a")
	t.Put(lib.Pair[int, string]{1, "y"}, "b")
	t.Put(lib.Pair[int, string]{3, "x"}, "again")
	return fmt.Sprint(lib.Equal[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{3, "x"}), lib.Equal[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}), lib.Index(xs, lib.Pair[int, string](lib.Pair[int, string]{})), len(lib.Uniq(xs...)), lib.IsZero[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), lib.IsZero(lib.Zero[lib.Pair[int, string]]()), a1, a2, s.Has(lib.Pair[int, string]{1, "y"}), d.Has(lib.Pair[int, string]{3, "x"}), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}) == lib.Some[lib.Pair[int, string]](lib.Pair[int, string]{3, "x"}), len(t.Keys()), t.Or(lib.Pair[int, string]{}, "def"))
}

func u00355() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{}), lib.Some(Pt{3, 4})}
	s := lib.Set[lib.Opt[Pt]]{}
	a1, a2 := s.Add(lib.Some(Pt{3, 4})), s.Add(lib.Some(Pt{3, 4}))
	d := lib.Dict[lib.Opt[Pt], int]{lib.Some(Pt{3, 4}): 1}
	d[lib.None[Pt]()]++
	g := lib.Group(xs, func(v lib.Opt[Pt]) bool { return v == lib.Opt[Pt](lib.Some(Pt{3, 4})) })
	p, q := lib.PairOf[lib.Opt[Pt], int](lib.Some(Pt{3, 4}), 1), lib.PairOf[lib.Opt[Pt], int](lib.Some(Pt{3, 4}), 1)
	t := lib.NewTable[lib.Opt[Pt], string]()
	t.Put(lib.Some(Pt{3, 4}), "a")
	t.Put(lib.None[Pt](), "b")
	t.Put(lib.Some(Pt{3, 4}), "again")
	return fmt.Sprint(lib.Equal[lib.Opt[Pt]](lib.Some(Pt{3, 4}), lib.Some(Pt{3, 4})), lib.Equal[lib.Opt[Pt]](lib.Some(Pt{3, 4}), lib.None[Pt]()), lib.Index(xs, lib.Opt[Pt](lib.Some(Pt{}))), len(lib.Uniq(xs...)), lib.IsZero[lib.Opt[Pt]](lib.Some(Pt{3, 4})), lib.IsZero(lib.Zero[lib.Opt[Pt]]()), a1, a2, s.Has(lib.None[Pt]()), d.Has(lib.Some(Pt{3, 4})), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[lib.Opt[Pt]](lib.Some(Pt{3, 4})) == lib.Some[lib.Opt[Pt]](lib.Some(Pt{3, 4})), len(t.Keys()), t.Or(lib.Some(Pt{}), "def"))
}

func u00356() string {
	xs := []int{3, 1, 2}
	var t *lib.Tree[int]
	for _, v := range append(xs, 1) {
		t = t.Insert(v)
	}
	var out []int
	t.Walk(func(v int) { out = append(out, v) })
	ps := []lib.Pair[int, string]{{3, "a"}, {1, "b"}, {2, "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[int, string]) int { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[int](3, 1, 2), lib.Max(int(1)), lib.Min[int](3, 1), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[int](3, 2), lib.SortedKeys(map[int]int{3: 1, 1: 2}), cmp.Compare[int](3, 1))
}

func u00357() string {
	xs := []string{"b", "a", "c"}
	var t *lib.Tree[string]
	for _, v := range append(xs, "a") {
		t = t.Insert(v)
	}
	var out []string
	t.Walk(func(v string) { out = append(out, v) })
	ps := []lib.Pair[string, string]{{"b", "a"}, {"a", "b"}, {"c", "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[string, string]) string { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[string]("b", "a", "c"), lib.Max(string("a")), lib.Min[string]("b", "a"), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[string]("b", "c"), lib.SortedKeys(map[string]int{"b": 1, "a": 2}), cmp.Compare[string]("b", "a"))
}

func u00358() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	var t *lib.Tree[MyInt]
	for _, v := range append(xs, MyInt(1)) {
		t = t.Insert(v)
	}
	var out []MyInt
	t.Walk(func(v MyInt) { out = append(out, v) })
	ps := []lib.Pair[MyInt, string]{{MyInt(3), "a"}, {MyInt(1), "b"}, {MyInt(2), "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[MyInt, string]) MyInt { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[MyInt](MyInt(3), MyInt(1), MyInt(2)), lib.Max(MyInt(MyInt(1))), lib.Min[MyInt](MyInt(3), MyInt(1)), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[MyInt](MyInt(3), MyInt(2)), lib.SortedKeys(map[MyInt]int{MyInt(3): 1, MyInt(1): 2}), cmp.Compare[MyInt](MyInt(3), MyInt(1)))
}

func u00359() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	var t *lib.Tree[lib.ID]
	for _, v := range append(xs, lib.ID(11)) {
		t = t.Insert(v)
	}
	var out []lib.ID
	t.Walk(func(v lib.ID) { out = append(out, v) })
	ps := []lib.Pair[lib.ID, string]{{lib.ID(3), "a"}, {lib.ID(11), "b"}, {lib.ID(2), "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[lib.ID, string]) lib.ID { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[lib.ID](lib.ID(3), lib.ID(11), lib.ID(2)), lib.Max(lib.ID(lib.ID(11))), lib.Min[lib.ID](lib.ID(3), lib.ID(11)), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[lib.ID](lib.ID(3), lib.ID(2)), lib.SortedKeys(map[lib.ID]int{lib.ID(3): 1, lib.ID(11): 2}), cmp.Compare[lib.ID](lib.ID(3), lib.ID(11)))
}

func u00360() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	var t *lib.Tree[mid.Level]
	for _, v := range append(xs, mid.Level(1)) {
		t = t.Insert(v)
	}
	var out []mid.Level
	t.Walk(func(v mid.Level) { out = append(out, v) })
	ps := []lib.Pair[mid.Level, string]{{mid.Level(3), "a"}, {mid.Level(1), "b"}, {mid.Level(2), "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[mid.Level, string]) mid.Level { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[mid.Level](mid.Level(3), mid.Level(1), mid.Level(2)), lib.Max(mid.Level(mid.Level(1))), lib.Min[mid.Level](mid.Level(3), mid.Level(1)), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[mid.Level](mid.Level(3), mid.Level(2)), lib.SortedKeys(map[mid.Level]int{mid.Level(3): 1, mid.Level(1): 2}), cmp.Compare[mid.Level](mid.Level(3), mid.Level(1)))
}

func u00361() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	var t *lib.Tree[time.Duration]
	for _, v := range append(xs, time.Millisecond) {
		t = t.Insert(v)
	}
	var out []time.Duration
	t.Walk(func(v time.Duration) { out = append(out, v) })
	ps := []lib.Pair[time.Duration, string]{{3 * time.Second, "a"}, {time.Millisecond, "b"}, {2 * time.Minute, "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[time.Duration, string]) time.Duration { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[time.Duration](3 * time.Second, time.Millisecond, 2 * time.Minute), lib.Max(time.Duration(time.Millisecond)), lib.Min[time.Duration](3 * time.Second, time.Millisecond), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[time.Duration](3 * time.Second, 2 * time.Minute), lib.SortedKeys(map[time.Duration]int{3 * time.Second: 1, time.Millisecond: 2}), cmp.Compare[time.Duration](3 * time.Second, time.Millisecond))
}

func u00362() string {
	c := lib.Counter[int](1)
	c()
	n := lib.Num[int]{3}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[int]{3, 1, 1}
	return fmt.Sprint(lib.Sum[int](3, 1, 1), lib.Sum[int](), c(), n.Plus(lib.Num[int]{1}).V, n.As(), v.Sum(), v.Map(func(x int) int { return x + x }), lib.Scale[int](3, 2.5), lib.Convert[int, float64](3), lib.Convert[int, uint8](1), lib.Convert[int, int](7))
}

func u00363() string {
	c := lib.Counter[MyInt](MyInt(1))
	c()
	n := lib.Num[MyInt]{MyInt(3)}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[MyInt]{MyInt(3), MyInt(1), MyInt(1)}
	return fmt.Sprint(lib.Sum[MyInt](MyInt(3), MyInt(1), MyInt(1)), lib.Sum[MyInt](), c(), n.Plus(lib.Num[MyInt]{MyInt(1)}).V, n.As(), v.Sum(), v.Map(func(x MyInt) MyInt { return x + x }), lib.Scale[MyInt](MyInt(3), 2.5), lib.Convert[MyInt, float64](MyInt(3)), lib.Convert[MyInt, uint8](MyInt(1)), lib.Convert[int, MyInt](7))
}

func u00364() string {
	c := lib.Counter[lib.ID](lib.ID(11))
	c()
	n := lib.Num[lib.ID]{lib.ID(3)}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[lib.ID]{lib.ID(3), lib.ID(11), lib.ID(11)}
	return fmt.Sprint(lib.Sum[lib.ID](lib.ID(3), lib.ID(11), lib.ID(11)), lib.Sum[lib.ID](), c(), n.Plus(lib.Num[lib.ID]{lib.ID(11)}).V, n.As(), v.Sum(), v.Map(func(x lib.ID) lib.ID { return x + x }), lib.Scale[lib.ID](lib.ID(3), 2.5), lib.Convert[lib.ID, float64](lib.ID(3)), lib.Convert[lib.ID, uint8](lib.ID(11)), lib.Convert[int, lib.ID](7))
}

func u00365() string {
	c := lib.Counter[mid.Level](mid.Level(1))
	c()
	n := lib.Num[mid.Level]{mid.Level(3)}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[mid.Level]{mid.Level(3), mid.Level(1), mid.Level(1)}
	return fmt.Sprint(lib.Sum[mid.Level](mid.Level(3), mid.Level(1), mid.Level(1)), lib.Sum[mid.Level](), c(), n.Plus(lib.Num[mid.Level]{mid.Level(1)}).V, n.As(), v.Sum(), v.Map(func(x mid.Level) mid.Level { return x + x }), lib.Scale[mid.Level](mid.Level(3), 2.5), lib.Convert[mid.Level, float64](mid.Level(3)), lib.Convert[mid.Level, uint8](mid.Level(1)), lib.Convert[int, mid.Level](7))
}

func u00366() string {
	c := lib.Counter[time.Duration](time.Millisecond)
	c()
	n := lib.Num[time.Duration]{3 * time.Second}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[time.Duration]{3 * time.Second, time.Millisecond, time.Millisecond}
	return fmt.Sprint(lib.Sum[time.Duration](3 * time.Second, time.Millisecond, time.Millisecond), lib.Sum[time.Duration](), c(), n.Plus(lib.Num[time.Duration]{time.Millisecond}).V, n.As(), v.Sum(), v.Map(func(x time.Duration) time.Duration { return x + x }), lib.Scale[time.Duration](3 * time.Second, 2.5), lib.Convert[time.Duration, float64](3 * time.Second), lib.Convert[time.Duration, uint8](time.Millisecond), lib.Convert[int, time.Duration](7))
}

func u00367() string {
	n := lib.Named[MyInt]{MyInt(3)}
	title := n.Title
	return fmt.Sprint(lib.Join[MyInt](MyInt(3), MyInt(1), MyInt(2)), lib.Join[MyInt](), n.Title(), title(), mid.Strings[MyInt](MyInt(3), MyInt(1)))
}

func u00368() string {
	n := lib.Named[Pt]{Pt{3, 4}}
	title := n.Title
	return fmt.Sprint(lib.Join[Pt](Pt{3, 4}, Pt{1, 2}, Pt{5, 6}), lib.Join[Pt](), n.Title(), title(), mid.Strings[Pt](Pt{3, 4}, Pt{1, 2}))
}

func u00369() string {
	n := lib.Named[*Pt]{pa}
	title := n.Title
	return fmt.Sprint(lib.Join[*Pt](pa, pb, pc), lib.Join[*Pt](), n.Title(), title(), mid.Strings[*Pt](pa, pb))
}

func u00370() string {
	n := lib.Named[Op]{opA}
	title := n.Title
	return fmt.Sprint(lib.Join[Op](opA, opB, opC), lib.Join[Op](), n.Title(), title(), mid.Strings[Op](opA, opB))
}

func u00371() string {
	n := lib.Named[Own]{Own{lib.Base{Name: "a"}, 3}}
	title := n.Title
	return fmt.Sprint(lib.Join[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}), lib.Join[Own](), n.Title(), title(), mid.Strings[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}))
}

func u00372() string {
	n := lib.Named[*Own]{oa}
	title := n.Title
	return fmt.Sprint(lib.Join[*Own](oa, ob, oc), lib.Join[*Own](), n.Title(), title(), mid.Strings[*Own](oa, ob))
}

func u00373() string {
	n := lib.Named[lib.ID]{lib.ID(3)}
	title := n.Title
	return fmt.Sprint(lib.Join[lib.ID](lib.ID(3), lib.ID(11), lib.ID(2)), lib.Join[lib.ID](), n.Title(), title(), mid.Strings[lib.ID](lib.ID(3), lib.ID(11)))
}

func u00374() string {
	n := lib.Named[lib.Point]{lib.Point{3, 4}}
	title := n.Title
	return fmt.Sprint(lib.Join[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}), lib.Join[lib.Point](), n.Title(), title(), mid.Strings[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}))
}

func u00375() string {
	n := lib.Named[*lib.Base]{ba}
	title := n.Title
	return fmt.Sprint(lib.Join[*lib.Base](ba, bb, bc), lib.Join[*lib.Base](), n.Title(), title(), mid.Strings[*lib.Base](ba, bb))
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

func u00380() string {
	n := lib.Named[*bytes.Buffer]{bufA}
	title := n.Title
	return fmt.Sprint(lib.Join[*bytes.Buffer](bufA, bufB, bufC), lib.Join[*bytes.Buffer](), n.Title(), title(), mid.Strings[*bytes.Buffer](bufA, bufB))
}

func u00381() string {
	n := lib.Named[netip.Addr]{ipA}
	title := n.Title
	return fmt.Sprint(lib.Join[netip.Addr](ipA, ipB, ipC), lib.Join[netip.Addr](), n.Title(), title(), mid.Strings[netip.Addr](ipA, ipB))
}

func u00382() string {
	return fmt.Sprint(lib.Map([]MyInt{MyInt(3), MyInt(1)}, MyInt.String))
}

func u00383() string {
	return fmt.Sprint(lib.Map([]Pt{Pt{3, 4}, Pt{1, 2}}, Pt.String))
}

func u00384() string {
	return fmt.Sprint(lib.Map([]*Pt{pa, pb}, (*Pt).String))
}

func u00385() string {
	return fmt.Sprint(lib.Map([]Op{opA, opB}, Op.String))
}

func u00386() string {
	return fmt.Sprint(lib.Map([]Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}}, Own.String))
}

func u00387() string {
	return fmt.Sprint(lib.Map([]*Own{oa, ob}, (*Own).String))
}

func u00388() string {
	return fmt.Sprint(lib.Map([]lib.ID{lib.ID(3), lib.ID(11)}, lib.ID.String))
}

func u00389() string {
	return fmt.Sprint(lib.Map([]lib.Point{lib.Point{3, 4}, lib.Point{1, 2}}, lib.Point.String))
}

func u00390() string {
	return fmt.Sprint(lib.Map([]*lib.Base{ba, bb}, (*lib.Base).String))
}

func u00391() string {
	return fmt.Sprint(lib.Map([]lib.Handler{hA, hB}, lib.Handler.String))
}

func u00392() string {
	return fmt.Sprint(lib.Map([]mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}}, mid.Rec.String))
}

func u00393() string {
	return fmt.Sprint(lib.Map([]mid.Level{mid.Level(3), mid.Level(1)}, mid.Level.String))
}

func u00394() string {
	return fmt.Sprint(lib.Map([]time.Duration{3 * time.Second, time.Millisecond}, time.Duration.String))
}

func u00395() string {
	return fmt.Sprint(lib.Map([]*bytes.Buffer{bufA, bufB}, (*bytes.Buffer).String))
}

func u00396() string {
	return fmt.Sprint(lib.Map([]netip.Addr{ipA, ipB}, netip.Addr.String))
}

func u00397() string {
	order, n := mid.Count[MyInt](MyInt(3), MyInt(1), MyInt(3))
	return fmt.Sprint(order, n, keyCount[MyInt](MyInt(3), MyInt(1), MyInt(3), MyInt(2)))
}

func u00398() string {
	order, n := mid.Count[Pt](Pt{3, 4}, Pt{1, 2}, Pt{3, 4})
	return fmt.Sprint(order, n, keyCount[Pt](Pt{3, 4}, Pt{1, 2}, Pt{3, 4}, Pt{5, 6}))
}

func u00399() string {
	order, n := mid.Count[*Pt](pa, pb, pa)
	return fmt.Sprint(order, n, keyCount[*Pt](pa, pb, pa, pc))
}

func u00400() string {
	order, n := mid.Count[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{lib.Base{Name: "a"}, 3})
	return fmt.Sprint(order, n, keyCount[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{lib.Base{Name: "a"}, 3}, Own{Rank: 2}))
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

func u00410() string {
	h := lib.Holder[Pt]{V: Pt{3, 4}}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[Pt](Pt{3, 4}, Pt{1, 2}), lib.Labels[Pt](), h.Show(), ph.Show(), show(), lib.Describe[Pt](Pt{5, 6}), mid.Both[lib.ID, Pt](4, Pt{1, 2}))
}

func u00411() string {
	h := lib.Holder[*Pt]{V: pa}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[*Pt](pa, pb), lib.Labels[*Pt](), h.Show(), ph.Show(), show(), lib.Describe[*Pt](pc), mid.Both[lib.ID, *Pt](4, pb))
}

func u00412() string {
	h := lib.Holder[Own]{V: Own{lib.Base{Name: "a"}, 3}}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[Own](Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}), lib.Labels[Own](), h.Show(), ph.Show(), show(), lib.Describe[Own](Own{Rank: 2}), mid.Both[lib.ID, Own](4, Own{lib.Base{Name: "b"}, 1}))
}

func u00413() string {
	h := lib.Holder[*Own]{V: oa}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[*Own](oa, ob), lib.Labels[*Own](), h.Show(), ph.Show(), show(), lib.Describe[*Own](oc), mid.Both[lib.ID, *Own](4, ob))
}

func u00414() string {
	h := lib.Holder[lib.Point]{V: lib.Point{3, 4}}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[lib.Point](lib.Point{3, 4}, lib.Point{1, 2}), lib.Labels[lib.Point](), h.Show(), ph.Show(), show(), lib.Describe[lib.Point](lib.Point{}), mid.Both[lib.ID, lib.Point](4, lib.Point{1, 2}))
}

func u00415() string {
	h := lib.Holder[*lib.Base]{V: ba}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[*lib.Base](ba, bb), lib.Labels[*lib.Base](), h.Show(), ph.Show(), show(), lib.Describe[*lib.Base](bc), mid.Both[lib.ID, *lib.Base](4, bb))
}

func u00416() string {
	h := lib.Holder[mid.Rec]{V: mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}), lib.Labels[mid.Rec](), h.Show(), ph.Show(), show(), lib.Describe[mid.Rec](mid.Rec{Base: lib.Base{Name: "t"}}), mid.Both[lib.ID, mid.Rec](4, mid.Rec{Code: 1}))
}

func u00417() string {
	return mid.Both[Pt, Pt](Pt{3, 4}, Pt{5, 6}) + mid.Both(Pt(Pt{1, 2}), lib.Point{1, 1})
}

func u00418() string {
	return mid.Both[*Pt, *Pt](pa, pc) + mid.Both((*Pt)(pb), lib.Point{1, 1})
}

func u00419() string {
	return mid.Both[Own, Own](Own{lib.Base{Name: "a"}, 3}, Own{Rank: 2}) + mid.Both(Own(Own{lib.Base{Name: "b"}, 1}), lib.Point{1, 1})
}

func u00420() string {
	return mid.Both[*Own, *Own](oa, oc) + mid.Both((*Own)(ob), lib.Point{1, 1})
}

func u00421() string {
	return mid.Both[lib.Point, lib.Point](lib.Point{3, 4}, lib.Point{}) + mid.Both(lib.Point(lib.Point{1, 2}), lib.Point{1, 1})
}

func u00422() string {
	return mid.Both[*lib.Base, *lib.Base](ba, bc) + mid.Both((*lib.Base)(bb), lib.Point{1, 1})
}

func u00423() string {
	return mid.Both[mid.Rec, mid.Rec](mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Base: lib.Base{Name: "t"}}) + mid.Both(mid.Rec(mid.Rec{Code: 1}), lib.Point{1, 1})
}

func u00424() string {
	return fmt.Sprint(lib.Tag[MyInt](MyInt(3)), lib.Tag(MyInt(MyInt(1))), lib.Map([]MyInt{MyInt(3), MyInt(2)}, lib.Tag[MyInt]))
}

func u00425() string {
	return fmt.Sprint(lib.Tag[lib.ID](lib.ID(3)), lib.Tag(lib.ID(lib.ID(11))), lib.Map([]lib.ID{lib.ID(3), lib.ID(2)}, lib.Tag[lib.ID]))
}

func u00426() string {
	return fmt.Sprint(lib.Tag[mid.Level](mid.Level(3)), lib.Tag(mid.Level(mid.Level(1))), lib.Map([]mid.Level{mid.Level(3), mid.Level(2)}, lib.Tag[mid.Level]))
}

func u00427() string {
	return fmt.Sprint(lib.IndexEq([]MyInt{MyInt(3), MyInt(1), MyInt(2)}, MyInt(MyInt(2))), lib.IndexEq[MyInt](nil, MyInt(3)))
}

func u00428() string {
	return fmt.Sprint(lib.IndexEq([]Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}, Pt(Pt{5, 6})), lib.IndexEq[Pt](nil, Pt{3, 4}))
}

func u00429() string {
	return fmt.Sprint(lib.IndexEq([]lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}, lib.ID(lib.ID(2))), lib.IndexEq[lib.ID](nil, lib.ID(3)))
}

func u00430() string {
	xs := []int{3, 1, 2}
	us := lib.Map(xs, func(int) string { return "u" })
	ps := lib.Map(xs, func(v int) lib.Pair[int, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[int, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[int, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(int(3), string("u"), string("w"))), ps)
}

func u00431() string {
	xs := []int{3, 1, 2}
	us := lib.Map(xs, func(int) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v int) lib.Pair[int, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[int, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[int, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(int(3), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00432() string {
	xs := []int{3, 1, 2}
	us := lib.Map(xs, func(int) *Own { return oa })
	ps := lib.Map(xs, func(v int) lib.Pair[int, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[int, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[int, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(int(3), (*Own)(oa), (*Own)(ob))), ps)
}

func u00433() string {
	xs := []int{3, 1, 2}
	us := lib.Map(xs, func(int) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v int) lib.Pair[int, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[int, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[int, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(int(3), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00434() string {
	xs := []string{"b", "a", "c"}
	us := lib.Map(xs, func(string) string { return "u" })
	ps := lib.Map(xs, func(v string) lib.Pair[string, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[string, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[string, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(string("b"), string("u"), string("w"))), ps)
}

func u00435() string {
	xs := []string{"b", "a", "c"}
	us := lib.Map(xs, func(string) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v string) lib.Pair[string, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[string, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[string, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(string("b"), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00436() string {
	xs := []string{"b", "a", "c"}
	us := lib.Map(xs, func(string) *Own { return oa })
	ps := lib.Map(xs, func(v string) lib.Pair[string, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[string, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[string, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(string("b"), (*Own)(oa), (*Own)(ob))), ps)
}

func u00437() string {
	xs := []string{"b", "a", "c"}
	us := lib.Map(xs, func(string) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v string) lib.Pair[string, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[string, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[string, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(string("b"), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00438() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	us := lib.Map(xs, func(MyInt) string { return "u" })
	ps := lib.Map(xs, func(v MyInt) lib.Pair[MyInt, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[MyInt, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[MyInt, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(MyInt(MyInt(3)), string("u"), string("w"))), ps)
}

func u00439() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	us := lib.Map(xs, func(MyInt) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v MyInt) lib.Pair[MyInt, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[MyInt, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[MyInt, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(MyInt(MyInt(3)), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00440() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	us := lib.Map(xs, func(MyInt) *Own { return oa })
	ps := lib.Map(xs, func(v MyInt) lib.Pair[MyInt, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[MyInt, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[MyInt, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(MyInt(MyInt(3)), (*Own)(oa), (*Own)(ob))), ps)
}

func u00441() string {
	xs := []MyInt{MyInt(3), MyInt(1), MyInt(2)}
	us := lib.Map(xs, func(MyInt) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v MyInt) lib.Pair[MyInt, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[MyInt, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[MyInt, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(MyInt(MyInt(3)), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00442() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}
	us := lib.Map(xs, func(Pt) string { return "u" })
	ps := lib.Map(xs, func(v Pt) lib.Pair[Pt, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[Pt, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Pt, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Pt(Pt{3, 4}), string("u"), string("w"))), ps)
}

func u00443() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}
	us := lib.Map(xs, func(Pt) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v Pt) lib.Pair[Pt, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[Pt, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Pt, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Pt(Pt{3, 4}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00444() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}
	us := lib.Map(xs, func(Pt) *Own { return oa })
	ps := lib.Map(xs, func(v Pt) lib.Pair[Pt, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[Pt, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Pt, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Pt(Pt{3, 4}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00445() string {
	xs := []Pt{Pt{3, 4}, Pt{1, 2}, Pt{5, 6}}
	us := lib.Map(xs, func(Pt) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v Pt) lib.Pair[Pt, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[Pt, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Pt, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Pt(Pt{3, 4}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00446() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}}
	us := lib.Map(xs, func(Arr) string { return "u" })
	ps := lib.Map(xs, func(v Arr) lib.Pair[Arr, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[Arr, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Arr, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Arr(Arr{[2]int{3, 4}, 1}), string("u"), string("w"))), ps)
}

func u00447() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}}
	us := lib.Map(xs, func(Arr) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v Arr) lib.Pair[Arr, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[Arr, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Arr, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Arr(Arr{[2]int{3, 4}, 1}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00448() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}}
	us := lib.Map(xs, func(Arr) *Own { return oa })
	ps := lib.Map(xs, func(v Arr) lib.Pair[Arr, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[Arr, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Arr, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Arr(Arr{[2]int{3, 4}, 1}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00449() string {
	xs := []Arr{Arr{[2]int{3, 4}, 1}, Arr{[2]int{1, 2}, 2}, Arr{n: 3}}
	us := lib.Map(xs, func(Arr) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v Arr) lib.Pair[Arr, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[Arr, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Arr, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Arr(Arr{[2]int{3, 4}, 1}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00450() string {
	xs := []*Pt{pa, pb, pc}
	us := lib.Map(xs, func(*Pt) string { return "u" })
	ps := lib.Map(xs, func(v *Pt) lib.Pair[*Pt, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[*Pt, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Pt, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Pt)(pa), string("u"), string("w"))), ps)
}

func u00451() string {
	xs := []*Pt{pa, pb, pc}
	us := lib.Map(xs, func(*Pt) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v *Pt) lib.Pair[*Pt, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[*Pt, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Pt, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Pt)(pa), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00452() string {
	xs := []*Pt{pa, pb, pc}
	us := lib.Map(xs, func(*Pt) *Own { return oa })
	ps := lib.Map(xs, func(v *Pt) lib.Pair[*Pt, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[*Pt, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Pt, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Pt)(pa), (*Own)(oa), (*Own)(ob))), ps)
}

func u00453() string {
	xs := []*Pt{pa, pb, pc}
	us := lib.Map(xs, func(*Pt) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v *Pt) lib.Pair[*Pt, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[*Pt, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Pt, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Pt)(pa), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00454() string {
	xs := []Op{opA, opB, opC}
	us := lib.Map(xs, func(Op) string { return "u" })
	ps := lib.Map(xs, func(v Op) lib.Pair[Op, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[Op, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Op, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Op(opA), string("u"), string("w"))), ps)
}

func u00455() string {
	xs := []Op{opA, opB, opC}
	us := lib.Map(xs, func(Op) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v Op) lib.Pair[Op, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[Op, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Op, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Op(opA), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00456() string {
	xs := []Op{opA, opB, opC}
	us := lib.Map(xs, func(Op) *Own { return oa })
	ps := lib.Map(xs, func(v Op) lib.Pair[Op, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[Op, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Op, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Op(opA), (*Own)(oa), (*Own)(ob))), ps)
}

func u00457() string {
	xs := []Op{opA, opB, opC}
	us := lib.Map(xs, func(Op) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v Op) lib.Pair[Op, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[Op, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Op, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Op(opA), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00458() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}}
	us := lib.Map(xs, func(Own) string { return "u" })
	ps := lib.Map(xs, func(v Own) lib.Pair[Own, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[Own, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Own, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Own(Own{lib.Base{Name: "a"}, 3}), string("u"), string("w"))), ps)
}

func u00459() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}}
	us := lib.Map(xs, func(Own) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v Own) lib.Pair[Own, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[Own, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Own, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Own(Own{lib.Base{Name: "a"}, 3}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00460() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}}
	us := lib.Map(xs, func(Own) *Own { return oa })
	ps := lib.Map(xs, func(v Own) lib.Pair[Own, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[Own, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Own, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Own(Own{lib.Base{Name: "a"}, 3}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00461() string {
	xs := []Own{Own{lib.Base{Name: "a"}, 3}, Own{lib.Base{Name: "b"}, 1}, Own{Rank: 2}}
	us := lib.Map(xs, func(Own) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v Own) lib.Pair[Own, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[Own, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[Own, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(Own(Own{lib.Base{Name: "a"}, 3}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00462() string {
	xs := []*Own{oa, ob, oc}
	us := lib.Map(xs, func(*Own) string { return "u" })
	ps := lib.Map(xs, func(v *Own) lib.Pair[*Own, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[*Own, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Own, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Own)(oa), string("u"), string("w"))), ps)
}

func u00463() string {
	xs := []*Own{oa, ob, oc}
	us := lib.Map(xs, func(*Own) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v *Own) lib.Pair[*Own, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[*Own, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Own, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Own)(oa), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00464() string {
	xs := []*Own{oa, ob, oc}
	us := lib.Map(xs, func(*Own) *Own { return oa })
	ps := lib.Map(xs, func(v *Own) lib.Pair[*Own, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[*Own, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Own, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Own)(oa), (*Own)(oa), (*Own)(ob))), ps)
}

func u00465() string {
	xs := []*Own{oa, ob, oc}
	us := lib.Map(xs, func(*Own) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v *Own) lib.Pair[*Own, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[*Own, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*Own, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*Own)(oa), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00466() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	us := lib.Map(xs, func(lib.ID) string { return "u" })
	ps := lib.Map(xs, func(v lib.ID) lib.Pair[lib.ID, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.ID, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.ID, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.ID(lib.ID(3)), string("u"), string("w"))), ps)
}

func u00467() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	us := lib.Map(xs, func(lib.ID) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.ID) lib.Pair[lib.ID, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.ID, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.ID, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.ID(lib.ID(3)), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00468() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	us := lib.Map(xs, func(lib.ID) *Own { return oa })
	ps := lib.Map(xs, func(v lib.ID) lib.Pair[lib.ID, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.ID, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.ID, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.ID(lib.ID(3)), (*Own)(oa), (*Own)(ob))), ps)
}

func u00469() string {
	xs := []lib.ID{lib.ID(3), lib.ID(11), lib.ID(2)}
	us := lib.Map(xs, func(lib.ID) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.ID) lib.Pair[lib.ID, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.ID, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.ID, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.ID(lib.ID(3)), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00470() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}}
	us := lib.Map(xs, func(lib.Point) string { return "u" })
	ps := lib.Map(xs, func(v lib.Point) lib.Pair[lib.Point, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.Point, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Point, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Point(lib.Point{3, 4}), string("u"), string("w"))), ps)
}

func u00471() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}}
	us := lib.Map(xs, func(lib.Point) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.Point) lib.Pair[lib.Point, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.Point, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Point, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Point(lib.Point{3, 4}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00472() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}}
	us := lib.Map(xs, func(lib.Point) *Own { return oa })
	ps := lib.Map(xs, func(v lib.Point) lib.Pair[lib.Point, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.Point, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Point, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Point(lib.Point{3, 4}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00473() string {
	xs := []lib.Point{lib.Point{3, 4}, lib.Point{1, 2}, lib.Point{}}
	us := lib.Map(xs, func(lib.Point) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.Point) lib.Pair[lib.Point, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.Point, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Point, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Point(lib.Point{3, 4}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00474() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}}
	us := lib.Map(xs, func(lib.Grid) string { return "u" })
	ps := lib.Map(xs, func(v lib.Grid) lib.Pair[lib.Grid, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.Grid, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Grid, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), string("u"), string("w"))), ps)
}

func u00475() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}}
	us := lib.Map(xs, func(lib.Grid) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.Grid) lib.Pair[lib.Grid, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.Grid, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Grid, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00476() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}}
	us := lib.Map(xs, func(lib.Grid) *Own { return oa })
	ps := lib.Map(xs, func(v lib.Grid) lib.Pair[lib.Grid, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.Grid, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Grid, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00477() string {
	xs := []lib.Grid{lib.Grid{Cells: [2]int{3, 4}, N: 1}, lib.Grid{Cells: [2]int{1, 2}}, lib.Grid{N: 3}}
	us := lib.Map(xs, func(lib.Grid) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.Grid) lib.Pair[lib.Grid, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.Grid, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Grid, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Grid(lib.Grid{Cells: [2]int{3, 4}, N: 1}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00478() string {
	xs := []*lib.Base{ba, bb, bc}
	us := lib.Map(xs, func(*lib.Base) string { return "u" })
	ps := lib.Map(xs, func(v *lib.Base) lib.Pair[*lib.Base, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[*lib.Base, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*lib.Base, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*lib.Base)(ba), string("u"), string("w"))), ps)
}

func u00479() string {
	xs := []*lib.Base{ba, bb, bc}
	us := lib.Map(xs, func(*lib.Base) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v *lib.Base) lib.Pair[*lib.Base, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[*lib.Base, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*lib.Base, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*lib.Base)(ba), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00480() string {
	xs := []*lib.Base{ba, bb, bc}
	us := lib.Map(xs, func(*lib.Base) *Own { return oa })
	ps := lib.Map(xs, func(v *lib.Base) lib.Pair[*lib.Base, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[*lib.Base, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*lib.Base, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*lib.Base)(ba), (*Own)(oa), (*Own)(ob))), ps)
}

func u00481() string {
	xs := []*lib.Base{ba, bb, bc}
	us := lib.Map(xs, func(*lib.Base) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v *lib.Base) lib.Pair[*lib.Base, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[*lib.Base, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*lib.Base, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*lib.Base)(ba), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00482() string {
	xs := []lib.Handler{hA, hB, hC}
	us := lib.Map(xs, func(lib.Handler) string { return "u" })
	ps := lib.Map(xs, func(v lib.Handler) lib.Pair[lib.Handler, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.Handler, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Handler, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Handler(hA), string("u"), string("w"))), ps)
}

func u00483() string {
	xs := []lib.Handler{hA, hB, hC}
	us := lib.Map(xs, func(lib.Handler) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.Handler) lib.Pair[lib.Handler, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.Handler, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Handler, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Handler(hA), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00484() string {
	xs := []lib.Handler{hA, hB, hC}
	us := lib.Map(xs, func(lib.Handler) *Own { return oa })
	ps := lib.Map(xs, func(v lib.Handler) lib.Pair[lib.Handler, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.Handler, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Handler, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Handler(hA), (*Own)(oa), (*Own)(ob))), ps)
}

func u00485() string {
	xs := []lib.Handler{hA, hB, hC}
	us := lib.Map(xs, func(lib.Handler) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.Handler) lib.Pair[lib.Handler, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.Handler, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Handler, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Handler(hA), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00486() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}}
	us := lib.Map(xs, func(mid.Rec) string { return "u" })
	ps := lib.Map(xs, func(v mid.Rec) lib.Pair[mid.Rec, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[mid.Rec, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Rec, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), string("u"), string("w"))), ps)
}

func u00487() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}}
	us := lib.Map(xs, func(mid.Rec) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v mid.Rec) lib.Pair[mid.Rec, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[mid.Rec, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Rec, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00488() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}}
	us := lib.Map(xs, func(mid.Rec) *Own { return oa })
	ps := lib.Map(xs, func(v mid.Rec) lib.Pair[mid.Rec, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[mid.Rec, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Rec, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00489() string {
	xs := []mid.Rec{mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}, mid.Rec{Code: 1}, mid.Rec{Base: lib.Base{Name: "t"}}}
	us := lib.Map(xs, func(mid.Rec) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v mid.Rec) lib.Pair[mid.Rec, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[mid.Rec, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Rec, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Rec(mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00490() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	us := lib.Map(xs, func(mid.Level) string { return "u" })
	ps := lib.Map(xs, func(v mid.Level) lib.Pair[mid.Level, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[mid.Level, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Level, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Level(mid.Level(3)), string("u"), string("w"))), ps)
}

func u00491() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	us := lib.Map(xs, func(mid.Level) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v mid.Level) lib.Pair[mid.Level, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[mid.Level, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Level, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Level(mid.Level(3)), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00492() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	us := lib.Map(xs, func(mid.Level) *Own { return oa })
	ps := lib.Map(xs, func(v mid.Level) lib.Pair[mid.Level, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[mid.Level, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Level, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Level(mid.Level(3)), (*Own)(oa), (*Own)(ob))), ps)
}

func u00493() string {
	xs := []mid.Level{mid.Level(3), mid.Level(1), mid.Level(2)}
	us := lib.Map(xs, func(mid.Level) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v mid.Level) lib.Pair[mid.Level, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[mid.Level, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[mid.Level, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(mid.Level(mid.Level(3)), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00494() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	us := lib.Map(xs, func(time.Duration) string { return "u" })
	ps := lib.Map(xs, func(v time.Duration) lib.Pair[time.Duration, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[time.Duration, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[time.Duration, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(time.Duration(3 * time.Second), string("u"), string("w"))), ps)
}

func u00495() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	us := lib.Map(xs, func(time.Duration) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v time.Duration) lib.Pair[time.Duration, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[time.Duration, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[time.Duration, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(time.Duration(3 * time.Second), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00496() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	us := lib.Map(xs, func(time.Duration) *Own { return oa })
	ps := lib.Map(xs, func(v time.Duration) lib.Pair[time.Duration, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[time.Duration, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[time.Duration, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(time.Duration(3 * time.Second), (*Own)(oa), (*Own)(ob))), ps)
}

func u00497() string {
	xs := []time.Duration{3 * time.Second, time.Millisecond, 2 * time.Minute}
	us := lib.Map(xs, func(time.Duration) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v time.Duration) lib.Pair[time.Duration, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[time.Duration, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[time.Duration, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(time.Duration(3 * time.Second), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00498() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC}
	us := lib.Map(xs, func(*bytes.Buffer) string { return "u" })
	ps := lib.Map(xs, func(v *bytes.Buffer) lib.Pair[*bytes.Buffer, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[*bytes.Buffer, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*bytes.Buffer, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*bytes.Buffer)(bufA), string("u"), string("w"))), ps)
}

func u00499() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC}
	us := lib.Map(xs, func(*bytes.Buffer) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v *bytes.Buffer) lib.Pair[*bytes.Buffer, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[*bytes.Buffer, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*bytes.Buffer, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*bytes.Buffer)(bufA), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00500() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC}
	us := lib.Map(xs, func(*bytes.Buffer) *Own { return oa })
	ps := lib.Map(xs, func(v *bytes.Buffer) lib.Pair[*bytes.Buffer, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[*bytes.Buffer, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*bytes.Buffer, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*bytes.Buffer)(bufA), (*Own)(oa), (*Own)(ob))), ps)
}

func u00501() string {
	xs := []*bytes.Buffer{bufA, bufB, bufC}
	us := lib.Map(xs, func(*bytes.Buffer) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v *bytes.Buffer) lib.Pair[*bytes.Buffer, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[*bytes.Buffer, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[*bytes.Buffer, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs((*bytes.Buffer)(bufA), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00502() string {
	xs := []netip.Addr{ipA, ipB, ipC}
	us := lib.Map(xs, func(netip.Addr) string { return "u" })
	ps := lib.Map(xs, func(v netip.Addr) lib.Pair[netip.Addr, string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[netip.Addr, string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[netip.Addr, string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(netip.Addr(ipA), string("u"), string("w"))), ps)
}

func u00503() string {
	xs := []netip.Addr{ipA, ipB, ipC}
	us := lib.Map(xs, func(netip.Addr) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v netip.Addr) lib.Pair[netip.Addr, lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[netip.Addr, lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[netip.Addr, lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(netip.Addr(ipA), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00504() string {
	xs := []netip.Addr{ipA, ipB, ipC}
	us := lib.Map(xs, func(netip.Addr) *Own { return oa })
	ps := lib.Map(xs, func(v netip.Addr) lib.Pair[netip.Addr, *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[netip.Addr, *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[netip.Addr, *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(netip.Addr(ipA), (*Own)(oa), (*Own)(ob))), ps)
}

func u00505() string {
	xs := []netip.Addr{ipA, ipB, ipC}
	us := lib.Map(xs, func(netip.Addr) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v netip.Addr) lib.Pair[netip.Addr, time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[netip.Addr, time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[netip.Addr, time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(netip.Addr(ipA), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00506() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}}
	us := lib.Map(xs, func(lib.Pair[int, string]) string { return "u" })
	ps := lib.Map(xs, func(v lib.Pair[int, string]) lib.Pair[lib.Pair[int, string], string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.Pair[int, string], string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Pair[int, string], string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), string("u"), string("w"))), ps)
}

func u00507() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}}
	us := lib.Map(xs, func(lib.Pair[int, string]) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.Pair[int, string]) lib.Pair[lib.Pair[int, string], lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.Pair[int, string], lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Pair[int, string], lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00508() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}}
	us := lib.Map(xs, func(lib.Pair[int, string]) *Own { return oa })
	ps := lib.Map(xs, func(v lib.Pair[int, string]) lib.Pair[lib.Pair[int, string], *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.Pair[int, string], *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Pair[int, string], *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), (*Own)(oa), (*Own)(ob))), ps)
}

func u00509() string {
	xs := []lib.Pair[int, string]{lib.Pair[int, string]{3, "x"}, lib.Pair[int, string]{1, "y"}, lib.Pair[int, string]{}}
	us := lib.Map(xs, func(lib.Pair[int, string]) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.Pair[int, string]) lib.Pair[lib.Pair[int, string], time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.Pair[int, string], time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Pair[int, string], time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Pair[int, string](lib.Pair[int, string]{3, "x"}), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00510() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{})}
	us := lib.Map(xs, func(lib.Opt[Pt]) string { return "u" })
	ps := lib.Map(xs, func(v lib.Opt[Pt]) lib.Pair[lib.Opt[Pt], string] { return lib.PairOf(v, string("w")) })
	t := lib.NewTable[string, lib.Pair[lib.Opt[Pt], string]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Opt[Pt], string])
	_, isQ := x.(lib.Pair[string, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Opt[Pt](lib.Some(Pt{3, 4})), string("u"), string("w"))), ps)
}

func u00511() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{})}
	us := lib.Map(xs, func(lib.Opt[Pt]) lib.Point { return lib.Point{7, 8} })
	ps := lib.Map(xs, func(v lib.Opt[Pt]) lib.Pair[lib.Opt[Pt], lib.Point] { return lib.PairOf(v, lib.Point(lib.Point{9, 9})) })
	t := lib.NewTable[string, lib.Pair[lib.Opt[Pt], lib.Point]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Opt[Pt], lib.Point])
	_, isQ := x.(lib.Pair[lib.Point, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Opt[Pt](lib.Some(Pt{3, 4})), lib.Point(lib.Point{7, 8}), lib.Point(lib.Point{9, 9}))), ps)
}

func u00512() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{})}
	us := lib.Map(xs, func(lib.Opt[Pt]) *Own { return oa })
	ps := lib.Map(xs, func(v lib.Opt[Pt]) lib.Pair[lib.Opt[Pt], *Own] { return lib.PairOf(v, (*Own)(ob)) })
	t := lib.NewTable[string, lib.Pair[lib.Opt[Pt], *Own]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Opt[Pt], *Own])
	_, isQ := x.(lib.Pair[*Own, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Opt[Pt](lib.Some(Pt{3, 4})), (*Own)(oa), (*Own)(ob))), ps)
}

func u00513() string {
	xs := []lib.Opt[Pt]{lib.Some(Pt{3, 4}), lib.None[Pt](), lib.Some(Pt{})}
	us := lib.Map(xs, func(lib.Opt[Pt]) time.Duration { return 7 * time.Hour })
	ps := lib.Map(xs, func(v lib.Opt[Pt]) lib.Pair[lib.Opt[Pt], time.Duration] { return lib.PairOf(v, time.Duration(8)) })
	t := lib.NewTable[string, lib.Pair[lib.Opt[Pt], time.Duration]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[lib.Opt[Pt], time.Duration])
	_, isQ := x.(lib.Pair[time.Duration, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs(lib.Opt[Pt](lib.Some(Pt{3, 4})), time.Duration(7 * time.Hour), time.Duration(8))), ps)
}

func u00514() string {
	var b IntBox
	b.Set(4)
	mb := mid.IntBox{Tag: "m"}
	mb.Set(5)
	var same *lib.Box[int] = &mb
	sp := mid.StrPair{"a", "b"}
	d := DurOpt(lib.Some(time.Second))
	pp := PtPair{Pt{1, 2}, pa}
	return fmt.Sprintf("%v %v %v %v %v %v %T %T %T", b.Get(), b.History(), same.Get(), sp.Swap(), d.OrElse(0), pp.Second.X, b, sp, d)
}

func u00515() string {
	c := lib.Make[Cfg]("x")
	d := lib.Make[Cfg, *Cfg]("yy")
	xs := []Own{{Rank: 1}, {Rank: 2}}
	n := hitAll(xs)
	n += hitAll[Own](xs)
	return fmt.Sprintf("%+v %+v %d %d", c, d, n, xs[1].Hits())
}

func u00516() string {
	o := Own{lib.Base{Name: "n"}, 1}
	o.Hit()
	hit := o.Hit
	hit()
	h := lib.Holder[*Own]{V: &o}
	hv := lib.Holder[Own]{V: o}
	o.Name = "changed"
	r := mid.Rec{Base: lib.Base{Name: "rec"}, Code: 2}
	hr := lib.Holder[*mid.Rec]{V: &r}
	r.Hit()
	label := lib.Base.Label
	return fmt.Sprint(h.Show(), hv.Show(), h.Show(), o.Hits(), lib.Labels(o, o), lib.Labels(&o, &o), hr.Show(), hr.V.Hits(), label(o.Base), lib.Describe(o), lib.Describe(&r))
}

func u00517() string {
	b := lib.NewBox(bytes.NewBufferString("x"))
	b.Get().WriteString("y")
	b.Update(func(buf *bytes.Buffer) *bytes.Buffer { buf.WriteByte('!'); return buf })
	ips := []netip.Addr{ipA, ipB, ipC}
	sorted := lib.SortBy(ips, func(a netip.Addr) string { return a.String() })
	slices.SortFunc(ips, netip.Addr.Compare)
	n := lib.Num[time.Duration]{time.Second}
	n.Inc()
	return fmt.Sprint(b.Get(), len(b.History()), sorted, ips, lib.Map(ips, netip.Addr.Is4), len(lib.Uniq(ipA, ipB, ipA)), lib.Sum(time.Second, time.Minute), lib.Max(time.Hour, time.Minute), n.V, lib.Join(time.Second, time.Millisecond), lib.Describe(ipC), lib.Describe(time.Second))
}

func u00518() string {
	f := lib.Max[int]
	g := lib.Map[int, string]
	h := lib.Zero[*Pt]
	k := (*lib.Stack[string]).Push
	var s lib.Stack[string]
	k(&s, "a")
	m := lib.Stack[string].Len
	fs := []func(...MyInt) MyInt{lib.Sum[MyInt]}
	return fmt.Sprint(f(1, 5, 2), g([]int{1}, func(i int) string { return fmt.Sprint(i + 1) }), h() == nil, m(s), s.Items(), fs[0](1, 2))
}

func u00519() string {
	r := &ring[Pt]{}
	n := lib.Fill[Pt](r, Pt{1, 2}, Pt{3, 4})
	got := mid.Drain[Pt](r)
	var c lib.Container[int] = &ring[int]{}
	c.Push(1)
	cs := []lib.Container[int]{c, &lib.Stack[int]{}, &lib.List[int]{}, mid.NewQueue(1, 2, 3)}
	total := 0
	for _, x := range cs {
		total += lib.Fill(x, 7)
	}
	return fmt.Sprint(n, got, r.Rest(), total)
}

func u00520() string {
	var s lib.Stack[int]
	ops := map[string]func(int){"push": s.Push}
	ops["push"](4)
	ops["push"](5)
	pop := s.Pop
	v, _ := pop()
	return fmt.Sprint(v, s.Len())
}

func u00521() string {
	var t struct {
		p lib.Pair[int, string]
		s lib.Stack[MyInt]
		b *lib.Box[int]
		q mid.Queue[Pt]
	}
	t.q.Push(Pt{1, 2})
	return fmt.Sprintf("%+v %v %v %v", t.p, t.s.Len(), t.b == nil, t.q.Len())
}

func u00522() string {
	g, err := lib.None[lib.Grid]().Unwrap()
	g.Cells[1] = 7
	a := lib.Zero[lib.Pair[Arr, int]]()
	a.First.a[0] = 5
	return fmt.Sprint(g, err, a)
}

func main() {
	show(1, "box int", u00001)
	show(2, "box string", u00002)
	show(3, "box MyInt", u00003)
	show(4, "box Pt", u00004)
	show(5, "box Arr", u00005)
	show(6, "box *Pt", u00006)
	show(7, "box Op", u00007)
	show(8, "box Own", u00008)
	show(9, "box *Own", u00009)
	show(10, "box lib.ID", u00010)
	show(11, "box lib.Point", u00011)
	show(12, "box lib.Grid", u00012)
	show(13, "box *lib.Base", u00013)
	show(14, "box lib.Handler", u00014)
	show(15, "box mid.Rec", u00015)
	show(16, "box mid.Level", u00016)
	show(17, "box Duration", u00017)
	show(18, "box *Buffer", u00018)
	show(19, "box netip.Addr", u00019)
	show(20, "box lib.Pair", u00020)
	show(21, "box lib.Opt", u00021)
	show(22, "stack method expressions int", u00022)
	show(23, "stack method expressions string", u00023)
	show(24, "stack method expressions MyInt", u00024)
	show(25, "stack method expressions Pt", u00025)
	show(26, "stack method expressions Arr", u00026)
	show(27, "stack method expressions *Pt", u00027)
	show(28, "stack method expressions Op", u00028)
	show(29, "stack method expressions Own", u00029)
	show(30, "stack method expressions *Own", u00030)
	show(31, "stack method expressions lib.ID", u00031)
	show(32, "stack method expressions lib.Point", u00032)
	show(33, "stack method expressions lib.Grid", u00033)
	show(34, "stack method expressions *lib.Base", u00034)
	show(35, "stack method expressions lib.Handler", u00035)
	show(36, "stack method expressions mid.Rec", u00036)
	show(37, "stack method expressions mid.Level", u00037)
	show(38, "stack method expressions Duration", u00038)
	show(39, "stack method expressions *Buffer", u00039)
	show(40, "stack method expressions netip.Addr", u00040)
	show(41, "stack method expressions lib.Pair", u00041)
	show(42, "stack method expressions lib.Opt", u00042)
	show(43, "container interface from lib int", u00043)
	show(44, "container interface from lib string", u00044)
	show(45, "container interface from lib MyInt", u00045)
	show(46, "container interface from lib Pt", u00046)
	show(47, "container interface from lib Arr", u00047)
	show(48, "container interface from lib *Pt", u00048)
	show(49, "container interface from lib Op", u00049)
	show(50, "container interface from lib Own", u00050)
	show(51, "container interface from lib *Own", u00051)
	show(52, "container interface from lib lib.ID", u00052)
	show(53, "container interface from lib lib.Point", u00053)
	show(54, "container interface from lib lib.Grid", u00054)
	show(55, "container interface from lib *lib.Base", u00055)
	show(56, "container interface from lib lib.Handler", u00056)
	show(57, "container interface from lib mid.Rec", u00057)
	show(58, "container interface from lib mid.Level", u00058)
	show(59, "container interface from lib Duration", u00059)
	show(60, "container interface from lib *Buffer", u00060)
	show(61, "container interface from lib netip.Addr", u00061)
	show(62, "container interface from lib lib.Pair", u00062)
	show(63, "container interface from lib lib.Opt", u00063)
	show(64, "source interface through mid int", u00064)
	show(65, "source interface through mid string", u00065)
	show(66, "source interface through mid MyInt", u00066)
	show(67, "source interface through mid Pt", u00067)
	show(68, "source interface through mid Arr", u00068)
	show(69, "source interface through mid *Pt", u00069)
	show(70, "source interface through mid Op", u00070)
	show(71, "source interface through mid Own", u00071)
	show(72, "source interface through mid *Own", u00072)
	show(73, "source interface through mid lib.ID", u00073)
	show(74, "source interface through mid lib.Point", u00074)
	show(75, "source interface through mid lib.Grid", u00075)
	show(76, "source interface through mid *lib.Base", u00076)
	show(77, "source interface through mid lib.Handler", u00077)
	show(78, "source interface through mid mid.Rec", u00078)
	show(79, "source interface through mid mid.Level", u00079)
	show(80, "source interface through mid Duration", u00080)
	show(81, "source interface through mid *Buffer", u00081)
	show(82, "source interface through mid netip.Addr", u00082)
	show(83, "source interface through mid lib.Pair", u00083)
	show(84, "source interface through mid lib.Opt", u00084)
	show(85, "func values across int", u00085)
	show(86, "func values across string", u00086)
	show(87, "func values across MyInt", u00087)
	show(88, "func values across Pt", u00088)
	show(89, "func values across Arr", u00089)
	show(90, "func values across *Pt", u00090)
	show(91, "func values across Op", u00091)
	show(92, "func values across Own", u00092)
	show(93, "func values across *Own", u00093)
	show(94, "func values across lib.ID", u00094)
	show(95, "func values across lib.Point", u00095)
	show(96, "func values across lib.Grid", u00096)
	show(97, "func values across *lib.Base", u00097)
	show(98, "func values across lib.Handler", u00098)
	show(99, "func values across mid.Rec", u00099)
	show(100, "func values across mid.Level", u00100)
	show(101, "func values across Duration", u00101)
	show(102, "func values across *Buffer", u00102)
	show(103, "func values across netip.Addr", u00103)
	show(104, "func values across lib.Pair", u00104)
	show(105, "func values across lib.Opt", u00105)
	show(106, "opt int", u00106)
	show(107, "opt string", u00107)
	show(108, "opt MyInt", u00108)
	show(109, "opt Pt", u00109)
	show(110, "opt Arr", u00110)
	show(111, "opt *Pt", u00111)
	show(112, "opt Op", u00112)
	show(113, "opt Own", u00113)
	show(114, "opt *Own", u00114)
	show(115, "opt lib.ID", u00115)
	show(116, "opt lib.Point", u00116)
	show(117, "opt lib.Grid", u00117)
	show(118, "opt *lib.Base", u00118)
	show(119, "opt lib.Handler", u00119)
	show(120, "opt mid.Rec", u00120)
	show(121, "opt mid.Level", u00121)
	show(122, "opt Duration", u00122)
	show(123, "opt *Buffer", u00123)
	show(124, "opt netip.Addr", u00124)
	show(125, "opt lib.Pair", u00125)
	show(126, "opt lib.Opt", u00126)
	show(127, "pair twin zip int", u00127)
	show(128, "pair twin zip string", u00128)
	show(129, "pair twin zip MyInt", u00129)
	show(130, "pair twin zip Pt", u00130)
	show(131, "pair twin zip Arr", u00131)
	show(132, "pair twin zip *Pt", u00132)
	show(133, "pair twin zip Op", u00133)
	show(134, "pair twin zip Own", u00134)
	show(135, "pair twin zip *Own", u00135)
	show(136, "pair twin zip lib.ID", u00136)
	show(137, "pair twin zip lib.Point", u00137)
	show(138, "pair twin zip lib.Grid", u00138)
	show(139, "pair twin zip *lib.Base", u00139)
	show(140, "pair twin zip lib.Handler", u00140)
	show(141, "pair twin zip mid.Rec", u00141)
	show(142, "pair twin zip mid.Level", u00142)
	show(143, "pair twin zip Duration", u00143)
	show(144, "pair twin zip *Buffer", u00144)
	show(145, "pair twin zip netip.Addr", u00145)
	show(146, "pair twin zip lib.Pair", u00146)
	show(147, "pair twin zip lib.Opt", u00147)
	show(148, "table memo int", u00148)
	show(149, "table memo string", u00149)
	show(150, "table memo MyInt", u00150)
	show(151, "table memo Pt", u00151)
	show(152, "table memo Arr", u00152)
	show(153, "table memo *Pt", u00153)
	show(154, "table memo Op", u00154)
	show(155, "table memo Own", u00155)
	show(156, "table memo *Own", u00156)
	show(157, "table memo lib.ID", u00157)
	show(158, "table memo lib.Point", u00158)
	show(159, "table memo lib.Grid", u00159)
	show(160, "table memo *lib.Base", u00160)
	show(161, "table memo lib.Handler", u00161)
	show(162, "table memo mid.Rec", u00162)
	show(163, "table memo mid.Level", u00163)
	show(164, "table memo Duration", u00164)
	show(165, "table memo *Buffer", u00165)
	show(166, "table memo netip.Addr", u00166)
	show(167, "table memo lib.Pair", u00167)
	show(168, "table memo lib.Opt", u00168)
	show(169, "describe safe must int", u00169)
	show(170, "describe safe must string", u00170)
	show(171, "describe safe must MyInt", u00171)
	show(172, "describe safe must Pt", u00172)
	show(173, "describe safe must Arr", u00173)
	show(174, "describe safe must *Pt", u00174)
	show(175, "describe safe must Op", u00175)
	show(176, "describe safe must Own", u00176)
	show(177, "describe safe must *Own", u00177)
	show(178, "describe safe must lib.ID", u00178)
	show(179, "describe safe must lib.Point", u00179)
	show(180, "describe safe must lib.Grid", u00180)
	show(181, "describe safe must *lib.Base", u00181)
	show(182, "describe safe must lib.Handler", u00182)
	show(183, "describe safe must mid.Rec", u00183)
	show(184, "describe safe must mid.Level", u00184)
	show(185, "describe safe must Duration", u00185)
	show(186, "describe safe must *Buffer", u00186)
	show(187, "describe safe must netip.Addr", u00187)
	show(188, "describe safe must lib.Pair", u00188)
	show(189, "describe safe must lib.Opt", u00189)
	show(190, "describe zero int", u00190)
	show(191, "describe zero string", u00191)
	show(192, "describe zero MyInt", u00192)
	show(193, "describe zero Pt", u00193)
	show(194, "describe zero Arr", u00194)
	show(195, "describe zero *Pt", u00195)
	show(196, "describe zero Op", u00196)
	show(197, "describe zero Own", u00197)
	show(198, "describe zero *Own", u00198)
	show(199, "describe zero lib.ID", u00199)
	show(200, "describe zero lib.Point", u00200)
	show(201, "describe zero lib.Grid", u00201)
	show(202, "describe zero *lib.Base", u00202)
	show(203, "describe zero lib.Handler", u00203)
	show(204, "describe zero mid.Rec", u00204)
	show(205, "describe zero mid.Level", u00205)
	show(206, "describe zero Duration", u00206)
	show(207, "describe zero *Buffer", u00207)
	show(208, "describe zero netip.Addr", u00208)
	show(209, "describe zero lib.Pair", u00209)
	show(210, "describe zero lib.Opt", u00210)
	show(211, "embedded in main int", u00211)
	show(212, "embedded in main string", u00212)
	show(213, "embedded in main MyInt", u00213)
	show(214, "embedded in main Pt", u00214)
	show(215, "embedded in main Arr", u00215)
	show(216, "embedded in main *Pt", u00216)
	show(217, "embedded in main Op", u00217)
	show(218, "embedded in main Own", u00218)
	show(219, "embedded in main *Own", u00219)
	show(220, "embedded in main lib.ID", u00220)
	show(221, "embedded in main lib.Point", u00221)
	show(222, "embedded in main lib.Grid", u00222)
	show(223, "embedded in main *lib.Base", u00223)
	show(224, "embedded in main lib.Handler", u00224)
	show(225, "embedded in main mid.Rec", u00225)
	show(226, "embedded in main mid.Level", u00226)
	show(227, "embedded in main Duration", u00227)
	show(228, "embedded in main *Buffer", u00228)
	show(229, "embedded in main netip.Addr", u00229)
	show(230, "embedded in main lib.Pair", u00230)
	show(231, "embedded in main lib.Opt", u00231)
	show(232, "mid registry queue int", u00232)
	show(233, "mid registry queue string", u00233)
	show(234, "mid registry queue MyInt", u00234)
	show(235, "mid registry queue Pt", u00235)
	show(236, "mid registry queue Arr", u00236)
	show(237, "mid registry queue *Pt", u00237)
	show(238, "mid registry queue Op", u00238)
	show(239, "mid registry queue Own", u00239)
	show(240, "mid registry queue *Own", u00240)
	show(241, "mid registry queue lib.ID", u00241)
	show(242, "mid registry queue lib.Point", u00242)
	show(243, "mid registry queue lib.Grid", u00243)
	show(244, "mid registry queue *lib.Base", u00244)
	show(245, "mid registry queue lib.Handler", u00245)
	show(246, "mid registry queue mid.Rec", u00246)
	show(247, "mid registry queue mid.Level", u00247)
	show(248, "mid registry queue Duration", u00248)
	show(249, "mid registry queue *Buffer", u00249)
	show(250, "mid registry queue netip.Addr", u00250)
	show(251, "mid registry queue lib.Pair", u00251)
	show(252, "mid registry queue lib.Opt", u00252)
	show(253, "mid wrappers int", u00253)
	show(254, "mid wrappers string", u00254)
	show(255, "mid wrappers MyInt", u00255)
	show(256, "mid wrappers Pt", u00256)
	show(257, "mid wrappers Arr", u00257)
	show(258, "mid wrappers *Pt", u00258)
	show(259, "mid wrappers Op", u00259)
	show(260, "mid wrappers Own", u00260)
	show(261, "mid wrappers *Own", u00261)
	show(262, "mid wrappers lib.ID", u00262)
	show(263, "mid wrappers lib.Point", u00263)
	show(264, "mid wrappers lib.Grid", u00264)
	show(265, "mid wrappers *lib.Base", u00265)
	show(266, "mid wrappers lib.Handler", u00266)
	show(267, "mid wrappers mid.Rec", u00267)
	show(268, "mid wrappers mid.Level", u00268)
	show(269, "mid wrappers Duration", u00269)
	show(270, "mid wrappers *Buffer", u00270)
	show(271, "mid wrappers netip.Addr", u00271)
	show(272, "mid wrappers lib.Pair", u00272)
	show(273, "mid wrappers lib.Opt", u00273)
	show(274, "local slice map fn types int", u00274)
	show(275, "local slice map fn types string", u00275)
	show(276, "local slice map fn types MyInt", u00276)
	show(277, "local slice map fn types Pt", u00277)
	show(278, "local slice map fn types Arr", u00278)
	show(279, "local slice map fn types *Pt", u00279)
	show(280, "local slice map fn types Op", u00280)
	show(281, "local slice map fn types Own", u00281)
	show(282, "local slice map fn types *Own", u00282)
	show(283, "local slice map fn types lib.ID", u00283)
	show(284, "local slice map fn types lib.Point", u00284)
	show(285, "local slice map fn types lib.Grid", u00285)
	show(286, "local slice map fn types *lib.Base", u00286)
	show(287, "local slice map fn types lib.Handler", u00287)
	show(288, "local slice map fn types mid.Rec", u00288)
	show(289, "local slice map fn types mid.Level", u00289)
	show(290, "local slice map fn types Duration", u00290)
	show(291, "local slice map fn types *Buffer", u00291)
	show(292, "local slice map fn types netip.Addr", u00292)
	show(293, "local slice map fn types lib.Pair", u00293)
	show(294, "local slice map fn types lib.Opt", u00294)
	show(295, "type names int", u00295)
	show(296, "type names string", u00296)
	show(297, "type names MyInt", u00297)
	show(298, "type names Pt", u00298)
	show(299, "type names Arr", u00299)
	show(300, "type names *Pt", u00300)
	show(301, "type names Op", u00301)
	show(302, "type names Own", u00302)
	show(303, "type names *Own", u00303)
	show(304, "type names lib.ID", u00304)
	show(305, "type names lib.Point", u00305)
	show(306, "type names lib.Grid", u00306)
	show(307, "type names *lib.Base", u00307)
	show(308, "type names lib.Handler", u00308)
	show(309, "type names mid.Rec", u00309)
	show(310, "type names mid.Level", u00310)
	show(311, "type names Duration", u00311)
	show(312, "type names *Buffer", u00312)
	show(313, "type names netip.Addr", u00313)
	show(314, "type names lib.Pair", u00314)
	show(315, "type names lib.Opt", u00315)
	show(316, "nested int", u00316)
	show(317, "nested string", u00317)
	show(318, "nested MyInt", u00318)
	show(319, "nested Pt", u00319)
	show(320, "nested Arr", u00320)
	show(321, "nested *Pt", u00321)
	show(322, "nested Op", u00322)
	show(323, "nested Own", u00323)
	show(324, "nested *Own", u00324)
	show(325, "nested lib.ID", u00325)
	show(326, "nested lib.Point", u00326)
	show(327, "nested lib.Grid", u00327)
	show(328, "nested *lib.Base", u00328)
	show(329, "nested lib.Handler", u00329)
	show(330, "nested mid.Rec", u00330)
	show(331, "nested mid.Level", u00331)
	show(332, "nested Duration", u00332)
	show(333, "nested *Buffer", u00333)
	show(334, "nested netip.Addr", u00334)
	show(335, "nested lib.Pair", u00335)
	show(336, "nested lib.Opt", u00336)
	show(337, "comparable int", u00337)
	show(338, "comparable string", u00338)
	show(339, "comparable MyInt", u00339)
	show(340, "comparable Pt", u00340)
	show(341, "comparable Arr", u00341)
	show(342, "comparable *Pt", u00342)
	show(343, "comparable Own", u00343)
	show(344, "comparable *Own", u00344)
	show(345, "comparable lib.ID", u00345)
	show(346, "comparable lib.Point", u00346)
	show(347, "comparable lib.Grid", u00347)
	show(348, "comparable *lib.Base", u00348)
	show(349, "comparable mid.Rec", u00349)
	show(350, "comparable mid.Level", u00350)
	show(351, "comparable Duration", u00351)
	show(352, "comparable *Buffer", u00352)
	show(353, "comparable netip.Addr", u00353)
	show(354, "comparable lib.Pair", u00354)
	show(355, "comparable lib.Opt", u00355)
	show(356, "ordered int", u00356)
	show(357, "ordered string", u00357)
	show(358, "ordered MyInt", u00358)
	show(359, "ordered lib.ID", u00359)
	show(360, "ordered mid.Level", u00360)
	show(361, "ordered Duration", u00361)
	show(362, "numbers int", u00362)
	show(363, "numbers MyInt", u00363)
	show(364, "numbers lib.ID", u00364)
	show(365, "numbers mid.Level", u00365)
	show(366, "numbers Duration", u00366)
	show(367, "stringer MyInt", u00367)
	show(368, "stringer Pt", u00368)
	show(369, "stringer *Pt", u00369)
	show(370, "stringer Op", u00370)
	show(371, "stringer Own", u00371)
	show(372, "stringer *Own", u00372)
	show(373, "stringer lib.ID", u00373)
	show(374, "stringer lib.Point", u00374)
	show(375, "stringer *lib.Base", u00375)
	show(376, "stringer lib.Handler", u00376)
	show(377, "stringer mid.Rec", u00377)
	show(378, "stringer mid.Level", u00378)
	show(379, "stringer Duration", u00379)
	show(380, "stringer *Buffer", u00380)
	show(381, "stringer netip.Addr", u00381)
	show(382, "method expression of the type argument MyInt", u00382)
	show(383, "method expression of the type argument Pt", u00383)
	show(384, "method expression of the type argument *Pt", u00384)
	show(385, "method expression of the type argument Op", u00385)
	show(386, "method expression of the type argument Own", u00386)
	show(387, "method expression of the type argument *Own", u00387)
	show(388, "method expression of the type argument lib.ID", u00388)
	show(389, "method expression of the type argument lib.Point", u00389)
	show(390, "method expression of the type argument *lib.Base", u00390)
	show(391, "method expression of the type argument lib.Handler", u00391)
	show(392, "method expression of the type argument mid.Rec", u00392)
	show(393, "method expression of the type argument mid.Level", u00393)
	show(394, "method expression of the type argument Duration", u00394)
	show(395, "method expression of the type argument *Buffer", u00395)
	show(396, "method expression of the type argument netip.Addr", u00396)
	show(397, "keyed in mid and main MyInt", u00397)
	show(398, "keyed in mid and main Pt", u00398)
	show(399, "keyed in mid and main *Pt", u00399)
	show(400, "keyed in mid and main Own", u00400)
	show(401, "keyed in mid and main *Own", u00401)
	show(402, "keyed in mid and main lib.ID", u00402)
	show(403, "keyed in mid and main lib.Point", u00403)
	show(404, "keyed in mid and main *lib.Base", u00404)
	show(405, "keyed in mid and main mid.Rec", u00405)
	show(406, "keyed in mid and main mid.Level", u00406)
	show(407, "keyed in mid and main Duration", u00407)
	show(408, "keyed in mid and main *Buffer", u00408)
	show(409, "keyed in mid and main netip.Addr", u00409)
	show(410, "labeled holder Pt", u00410)
	show(411, "labeled holder *Pt", u00411)
	show(412, "labeled holder Own", u00412)
	show(413, "labeled holder *Own", u00413)
	show(414, "labeled holder lib.Point", u00414)
	show(415, "labeled holder *lib.Base", u00415)
	show(416, "labeled holder mid.Rec", u00416)
	show(417, "stringer and labeled Pt", u00417)
	show(418, "stringer and labeled *Pt", u00418)
	show(419, "stringer and labeled Own", u00419)
	show(420, "stringer and labeled *Own", u00420)
	show(421, "stringer and labeled lib.Point", u00421)
	show(422, "stringer and labeled *lib.Base", u00422)
	show(423, "stringer and labeled mid.Rec", u00423)
	show(424, "stringer int MyInt", u00424)
	show(425, "stringer int lib.ID", u00425)
	show(426, "stringer int mid.Level", u00426)
	show(427, "self equal MyInt", u00427)
	show(428, "self equal Pt", u00428)
	show(429, "self equal lib.ID", u00429)
	show(430, "two type arguments int string", u00430)
	show(431, "two type arguments int lib.Point", u00431)
	show(432, "two type arguments int *Own", u00432)
	show(433, "two type arguments int Duration", u00433)
	show(434, "two type arguments string string", u00434)
	show(435, "two type arguments string lib.Point", u00435)
	show(436, "two type arguments string *Own", u00436)
	show(437, "two type arguments string Duration", u00437)
	show(438, "two type arguments MyInt string", u00438)
	show(439, "two type arguments MyInt lib.Point", u00439)
	show(440, "two type arguments MyInt *Own", u00440)
	show(441, "two type arguments MyInt Duration", u00441)
	show(442, "two type arguments Pt string", u00442)
	show(443, "two type arguments Pt lib.Point", u00443)
	show(444, "two type arguments Pt *Own", u00444)
	show(445, "two type arguments Pt Duration", u00445)
	show(446, "two type arguments Arr string", u00446)
	show(447, "two type arguments Arr lib.Point", u00447)
	show(448, "two type arguments Arr *Own", u00448)
	show(449, "two type arguments Arr Duration", u00449)
	show(450, "two type arguments *Pt string", u00450)
	show(451, "two type arguments *Pt lib.Point", u00451)
	show(452, "two type arguments *Pt *Own", u00452)
	show(453, "two type arguments *Pt Duration", u00453)
	show(454, "two type arguments Op string", u00454)
	show(455, "two type arguments Op lib.Point", u00455)
	show(456, "two type arguments Op *Own", u00456)
	show(457, "two type arguments Op Duration", u00457)
	show(458, "two type arguments Own string", u00458)
	show(459, "two type arguments Own lib.Point", u00459)
	show(460, "two type arguments Own *Own", u00460)
	show(461, "two type arguments Own Duration", u00461)
	show(462, "two type arguments *Own string", u00462)
	show(463, "two type arguments *Own lib.Point", u00463)
	show(464, "two type arguments *Own *Own", u00464)
	show(465, "two type arguments *Own Duration", u00465)
	show(466, "two type arguments lib.ID string", u00466)
	show(467, "two type arguments lib.ID lib.Point", u00467)
	show(468, "two type arguments lib.ID *Own", u00468)
	show(469, "two type arguments lib.ID Duration", u00469)
	show(470, "two type arguments lib.Point string", u00470)
	show(471, "two type arguments lib.Point lib.Point", u00471)
	show(472, "two type arguments lib.Point *Own", u00472)
	show(473, "two type arguments lib.Point Duration", u00473)
	show(474, "two type arguments lib.Grid string", u00474)
	show(475, "two type arguments lib.Grid lib.Point", u00475)
	show(476, "two type arguments lib.Grid *Own", u00476)
	show(477, "two type arguments lib.Grid Duration", u00477)
	show(478, "two type arguments *lib.Base string", u00478)
	show(479, "two type arguments *lib.Base lib.Point", u00479)
	show(480, "two type arguments *lib.Base *Own", u00480)
	show(481, "two type arguments *lib.Base Duration", u00481)
	show(482, "two type arguments lib.Handler string", u00482)
	show(483, "two type arguments lib.Handler lib.Point", u00483)
	show(484, "two type arguments lib.Handler *Own", u00484)
	show(485, "two type arguments lib.Handler Duration", u00485)
	show(486, "two type arguments mid.Rec string", u00486)
	show(487, "two type arguments mid.Rec lib.Point", u00487)
	show(488, "two type arguments mid.Rec *Own", u00488)
	show(489, "two type arguments mid.Rec Duration", u00489)
	show(490, "two type arguments mid.Level string", u00490)
	show(491, "two type arguments mid.Level lib.Point", u00491)
	show(492, "two type arguments mid.Level *Own", u00492)
	show(493, "two type arguments mid.Level Duration", u00493)
	show(494, "two type arguments Duration string", u00494)
	show(495, "two type arguments Duration lib.Point", u00495)
	show(496, "two type arguments Duration *Own", u00496)
	show(497, "two type arguments Duration Duration", u00497)
	show(498, "two type arguments *Buffer string", u00498)
	show(499, "two type arguments *Buffer lib.Point", u00499)
	show(500, "two type arguments *Buffer *Own", u00500)
	show(501, "two type arguments *Buffer Duration", u00501)
	show(502, "two type arguments netip.Addr string", u00502)
	show(503, "two type arguments netip.Addr lib.Point", u00503)
	show(504, "two type arguments netip.Addr *Own", u00504)
	show(505, "two type arguments netip.Addr Duration", u00505)
	show(506, "two type arguments lib.Pair string", u00506)
	show(507, "two type arguments lib.Pair lib.Point", u00507)
	show(508, "two type arguments lib.Pair *Own", u00508)
	show(509, "two type arguments lib.Pair Duration", u00509)
	show(510, "two type arguments lib.Opt string", u00510)
	show(511, "two type arguments lib.Opt lib.Point", u00511)
	show(512, "two type arguments lib.Opt *Own", u00512)
	show(513, "two type arguments lib.Opt Duration", u00513)
	show(514, "aliases of instantiations", u00514)
	show(515, "pointer method constraint", u00515)
	show(516, "type embedding a lib type", u00516)
	show(517, "std types", u00517)
	show(518, "instantiated function values", u00518)
	show(519, "main implements lib interfaces", u00519)
	show(520, "method values in a map", u00520)
	show(521, "zero struct of lib generics", u00521)
	show(522, "zero array inside lib generic", u00522)
}
