package lib

import (
	"io"
	"time"
	"unsafe"

	"DefinedOverForeignLiteralAlias/far"
)

type Base struct{ ID int }

func (b Base) Hello() string { return "hello" }
func (b *Base) Inc()         { b.ID++ }

type (
	F0 = func()
	F1 = func(far.T, *far.T) (sum int, err error)
	F2 = func(prefix string, xs ...far.T) string
	F3 = func(func(int) string, map[string][]far.Pair[int, string]) [2]int
	F4 = func(r io.Reader, d time.Duration) (chan<- int, <-chan far.I)
	F5 = func(p unsafe.Pointer, _ any, b byte, r rune) uintptr
	F6 = func(a, b int, _ string) (x, y int)
	S0 = struct{}
	S1 = struct {
		A, B int
		C    []far.T `json:"c,omitempty" xml:"x"`
		D    map[string]*far.T
		E    error `json:"-"`
	}
	S2 = struct {
		Base
		*far.T
		io.Writer
		N int
	}
	S3 = struct {
		In  struct{ X, Y int }
		Arr [3]struct{ Z string }
		P   *struct{ Q int }
		Fn  func(struct{ W int }) int
	}
	S4 = struct {
		far.Pair[int, string]
		F  F2
		Du time.Duration
		G  [4]byte
	}
	G1[T any]               = func(T, []T) T
	G2[K comparable, V any] = struct {
		Key K
		Val V
		M   map[K]V
	}
	F7 = func(interface{ Get() int }, int) interface{}
	S5 = struct {
		V interface{ Get() int }
		io.Writer
	}
	Self = struct{ Next *Node }
)
type Node struct {
	Self
	V int
}

func Call(f F1) int  { n, _ := f(far.T{V: 1}, &far.T{V: 2}); return n }
func Take(s S1) int  { return s.A + s.B + len(s.C) }
func Make() S1       { return S1{A: 1, B: 2, C: []far.T{{V: 3}}} }
func Take3(s S3) int { return s.In.X }

func Get(s S5) int { return s.V.Get() }
