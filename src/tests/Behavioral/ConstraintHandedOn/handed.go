// This package's constraints handed to its own generics and to lib's.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"

	"ConstraintHandedOn/lib"
	"ConstraintHandedOn/sealed"
)

type hid int
type HW struct{ n int }
type HP struct{ n int }

func (i hid) Name() string   { return fmt.Sprint("hid", int(i)) }
func (i hid) String() string { return "#" + i.Name() }
func (i hid) Size() int      { return 1 }
func (w HW) Name() string    { return fmt.Sprint("w", w.n) }
func (w HW) Size() int       { return w.n }
func (w HW) String() string  { return "HW!" }
func (p *HP) Name() string   { p.n++; return fmt.Sprint("p", p.n) }
func (p *HP) Size() int      { return p.n }
func (p *HP) String() string { return "HP!" }

// this package's constraints, handed to lib's
type hboth interface {
	Name() string
	String() string
}
type hthree interface {
	fmt.Stringer
	lib.Named
	Size() int
}
type hnum interface {
	~int | ~uint8
	Name() string
	String() string
}

func a[T hboth](t T) string           { return lib.Show(t) + fmtS(t) }
func b[T hthree](t T) string          { return lib.ShowBig(t) + fmtS(t) + a(t) + lib.Show(t) }
func c[T hnum](t T) string            { return a(t) + lib.Show(t+1) + fmtS(t*2) + fmt.Sprint(t%3, t<<1) }
func fmtS[T fmt.Stringer](t T) string { return "<" + t.String() + ">" }
func d[T interface {
	comparable
	Name() string
}](x, y T) (bool, string) {
	k := &lib.Keep[T]{}
	k.Add(x)
	k.Add(y)
	return x == y, k.All()
}

// equal method sets, handed to each other
type e1 interface{ Name() string }
type e2 interface{ Name() string }

func f1[T e1](t T, n int) string {
	if n == 0 {
		return t.Name()
	}
	return "1" + f2(t, n-1)
}
func f2[T e2](t T, n int) string {
	if n == 0 {
		return t.Name()
	}
	return "2" + t.Name()
}

type htree[K interface {
	cmp.Ordered
	Name() string
}] struct {
	ks []K
}

func (t *htree[K]) put(k K) { t.ks = append(t.ks, k); slices.Sort(t.ks) }
func (t *htree[K]) str() (s string) {
	i, ok := slices.BinarySearch(t.ks, t.ks[1])
	return fmt.Sprint(i, ok, lib.Best(t.ks...), min(t.ks[0], t.ks[1]).Name())
}

type sorter[T lib.Ord] []T

func (s sorter[T]) Len() int           { return len(s) }
func (s sorter[T]) Less(i, j int) bool { return s[i] < s[j] }
func (s sorter[T]) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func handed() {
	fmt.Println(sealed.All(sealed.S{}))
	fmt.Println(sealed.Un(sealed.S{}))
	plain()
	fmt.Println(a(HW{1}), a(hid(2)))
	fmt.Println(b(HW{3}), b(hid(4)))
	fmt.Println(c(hid(5)))
	fmt.Println(d(HW{1}, HW{1}))
	fmt.Println(d(hid(1), hid(2)))
	fmt.Println(f1(HW{7}, 3), f2(hid(1), 2))
	var n hboth = HW{9}
	fmt.Println(a(n))
	var t3 hthree = HW{4}
	fmt.Println(b(t3))
	t := &htree[hid]{}
	t.put(3)
	t.put(1)
	t.put(2)
	fmt.Println(t.str(), lib.Best(hid(1), hid(9), hid(4)), lib.Max(hid(3), 2))
	fmt.Println(lib.Half(hid(9)))
	s := sorter[hid]{3, 1, 2}
	sort.Sort(s)
	fmt.Println(s, sort.IsSorted(s))
	_, isE1 := any(HW{}).(e1)
	_, isBoth := any(hid(1)).(hboth)
	fmt.Println(isE1, isBoth)
}

type namer interface{ Name() string }
type wide interface {
	Name() string
	Size() int
}
type PW struct{ n int }

func (w PW) Name() string { return "w" }
func (w PW) Size() int    { return w.n }

func plainShow[T namer](t T) string { return t.Name() }

type Hold[T namer] struct{ v T }

func (h Hold[T]) S() string { return h.v.Name() }

func pass[T wide](t T) string { return plainShow(t) + Hold[T]{t}.S() }
func str[T interface {
	String() string
	Size() int
}](t T) string {
	return sh(t)
}
func sh[T fmt.Stringer](t T) string { return t.String() }

type PX int

func (x PX) String() string { return "x" }
func (x PX) Size() int      { return 1 }

func plain() { fmt.Println(pass(PW{1}), str(PX(1))) }
