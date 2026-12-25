// Package lib declares carriers over constraints whose type argument no method settles, with methods of unusual names
// and signatures, and names its own instantiations of them.
package lib

import "fmt"

type Namer[U any] interface{ ToString() string }
type Hasher[U any] interface{ GetHashCode() int }
type Typer[U any] interface{ GetType() string }
type Eq[U any] interface{ Equals(o int) bool }
type Self[U any] interface{ Tag() string }
type Multi[U any] interface {
	Pair() (int, string)
	Sum(xs ...int) int
	Each(fn func(int))
	Reset()
	Fill(dst []int, m map[string]int) (n int, err error)
}

type Tag string

func (t Tag) ToString() string    { return "ts " + string(t) }
func (t Tag) GetHashCode() int    { return len(t) }
func (t Tag) GetType() string     { return "type " + string(t) }
func (t Tag) Equals(o int) bool   { return len(t) == o }
func (t Tag) Tag() string         { return "self " + string(t) }
func (t Tag) Pair() (int, string) { return len(t), string(t) }
func (t Tag) Reset()              {}
func (t Tag) Sum(xs ...int) int {
	n := len(t)
	for _, x := range xs {
		n += x
	}
	return n
}
func (t Tag) Each(fn func(int)) {
	for i := range len(t) {
		fn(i)
	}
}
func (t Tag) Fill(dst []int, m map[string]int) (n int, err error) {
	for i := range dst {
		dst[i] = len(t) + i
	}
	m[string(t)] = len(dst)
	if len(dst) == 0 {
		return 0, fmt.Errorf("empty %s", string(t))
	}
	return len(dst), nil
}

type HN[T Namer[U], U any] struct {
	V T
	U U
}

func (h HN[T, U]) Show() string { return fmt.Sprint(h.V.ToString(), " ", h.U) }

type HH[T Hasher[U], U any] struct {
	V T
	U U
}

func (h HH[T, U]) Show() string { return fmt.Sprint(h.V.GetHashCode(), " ", h.U) }

type HT[T Typer[U], U any] struct {
	V T
	U U
}

func (h HT[T, U]) Show() string { return fmt.Sprint(h.V.GetType(), " ", h.U) }

type HE[T Eq[U], U any] struct {
	V T
	U U
}

func (h HE[T, U]) Show() string { return fmt.Sprint(h.V.Equals(3), " ", h.U) }

type HS[T Self[U], U any] struct {
	V T
	U U
}

func (h HS[T, U]) Show() string { return fmt.Sprint(h.V.Tag(), " ", h.U) }

type HM[T Multi[U], U any] struct {
	V T
	U U
}

func (h HM[T, U]) Show() string {
	n, s := h.V.Pair()
	total := 0
	h.V.Each(func(i int) { total += i })
	h.V.Reset()
	dst := make([]int, 2)
	m := map[string]int{}
	k, err := h.V.Fill(dst, m)
	_, err2 := h.V.Fill(nil, m)
	return fmt.Sprint(n, s, h.V.Sum(), h.V.Sum(1, 2), h.V.Sum(dst...), total, k, err, err2, dst, m, h.U)
}

func Report() []string {
	out := []string{}
	t := Tag("abc")
	out = append(out, HN[Tag, int]{t, 1}.Show(), HH[Tag, string]{t, "h"}.Show(), HT[Tag, float64]{t, 2.5}.Show(),
		HE[Tag, bool]{t, true}.Show(), HS[Tag, rune]{t, 'x'}.Show(), HM[Tag, int]{t, 7}.Show(), HM[Tag, string]{"z", "y"}.Show())
	g := HN[Tag, string]{t, "g"}.Show
	out = append(out, g(), fmt.Sprintf("%T %v", HS[Tag, int]{}, HE[Tag, int]{t, 4}))
	return out
}
