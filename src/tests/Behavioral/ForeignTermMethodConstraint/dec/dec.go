package dec

import (
	"strconv"

	"ForeignTermMethodConstraint/num"
)

// Two number types and a struct type, each with the methods the constraints below ask for.
type D32 int32
type D64 int64
type Pair struct{ Hi, Lo int64 }

type Types interface{ D32 | D64 | Pair }

type Ints interface{ ~int32 | ~int64 }

type Num[T Types] interface {
	Add(T) T
	Sign() int
}

type Named interface{ Name() string }

type Scaled[T any] interface {
	Scale(n int) T
}

// All lists a type set and methods, and names its implementer.
type All[T any] interface {
	Types
	Add(T) T
	Sign() int
}

// Shown lists a type set and a method, and names nobody.
type Shown interface {
	Ints
	Name() string
}

type less[T any] interface {
	Ints
	Less(T) bool
}

func (d D32) Add(o D32) D32    { return d + o }
func (d D64) Add(o D64) D64    { return d + o }
func (p Pair) Add(o Pair) Pair { return Pair{p.Hi + o.Hi, p.Lo + o.Lo} }
func (d D32) Sign() int        { return int(d) }
func (d D64) Sign() int        { return int(d) }
func (p Pair) Sign() int       { return int(p.Hi) }
func (d D32) Name() string     { return "D32:" + strconv.Itoa(int(d)) }
func (d D64) Name() string     { return "D64:" + strconv.Itoa(int(d)) }
func (p Pair) Name() string    { return "Pair" }
func (d D32) Scale(n int) D32  { return d * D32(n) }
func (d D64) Scale(n int) D64  { return d * D64(n) }
func (d D32) Less(o D32) bool  { return d < o }
func (d D64) Less(o D64) bool  { return d < o }

// Min is constrained by an unexported interface of this package.
func Min[T less[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

// Total writes its constraint in place, methods and all; Twice writes one that names nobody.
func Total[T interface {
	Types
	Add(T) T
}](vs ...T) (t T) {
	for _, v := range vs {
		t = t.Add(v)
	}
	return t
}

func Twice[T interface {
	Ints
	Name() string
}](v T) string {
	return (v + v).Name()
}

// Join takes the interfaces themselves.
func Join[T interface {
	Types
	Num[T]
	Named
}](vs []T) string {
	s := ""
	for _, v := range vs {
		s += v.Name() + ";"
	}
	return s
}

// Wide is another package's type, under an alias.
type Wide = num.Num

type Wides interface{ D32 | Wide }

type Number[T Wides] interface {
	Add(T) T
	Less(T) bool
	ToString(int32) string
}

func (d D32) ToString(s int32) string { return strconv.Itoa(int(d)) + "e-" + strconv.Itoa(int(s)) }

func Max[T interface {
	Wides
	Number[T]
}](a, b T) T {
	if a.Less(b) {
		return b
	}
	return a
}

// Printed lists another package's type and a method. This package calls none of the functions below with a type.
type Printed interface {
	Wides
	ToString(int32) string
}

func Print[T Printed](v T) string { return "<" + v.ToString(1) + ">" }

func both[T Printed](v T) string { return Print(v) + v.ToString(2) }

func PrintTwice[T Printed](v T) string { return both(v) }

// Keep calls no method of its constraint.
func Keep[T Printed](v T) T { return v }
