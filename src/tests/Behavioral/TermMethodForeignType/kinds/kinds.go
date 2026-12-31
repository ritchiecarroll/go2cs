// Package kinds declares types with a method, which other packages give to constraints that have a type term beside it.
package kinds

import "fmt"

type Date32 int32

func (d Date32) Text() string { return fmt.Sprintf("d32:%d", int32(d)) }

type Date64 int64

func (d Date64) Text() string { return fmt.Sprintf("d64:%d", int64(d)) }

type Dec32 int32

func (a Dec32) Add(b Dec32) Dec32 { return a + b }

func (a Dec32) Less(b Dec32) bool { return a < b }

func (a Dec32) String() string { return fmt.Sprintf("dec32(%d)", int32(a)) }

type Dec128 struct{ hi, lo int64 }

func NewDec128(lo int64) Dec128 { return Dec128{0, lo} }

func (a Dec128) Add(b Dec128) Dec128 { return Dec128{a.hi + b.hi, a.lo + b.lo} }

func (a Dec128) Less(b Dec128) bool { return a.hi < b.hi || a.hi == b.hi && a.lo < b.lo }

func (a Dec128) String() string { return fmt.Sprintf("dec128(%d,%d)", a.hi, a.lo) }

type Decimals interface{ Dec32 | Dec128 }

type Num[T Decimals] interface {
	Add(T) T
	Less(T) bool
	fmt.Stringer
}

type Tag string

func (t Tag) Name() string { return "tag " + string(t) }

type List []int

func (l List) Name() string { return fmt.Sprint("list", len(l)) }

type Set map[string]int

func (s Set) Name() string { return fmt.Sprint("set", len(s)) }

type Vec [3]int

func (v Vec) Name() string { return fmt.Sprint("vec", v[1]) }

type K int

func (k K) Name() string { return fmt.Sprint("k", int(k)) }

func (k K) Count() int { return int(k) + 1 }

func (k K) Next(o K) K { return k*10 + o }
