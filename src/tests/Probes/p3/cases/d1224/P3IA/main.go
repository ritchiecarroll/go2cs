package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

const (
	k    = 7
	kf   = 7.0
	ks   = "ks"
	kb   = k > 3
	kr   = 'r'
	kbig = 1 << 40
	kc   = 2i
)

const (
	i0 = iota
	i1
	i2
)

type Small uint8
type F float64
type Name string

type Box[T any] struct{ v []T }

func (b *Box[T]) Put(v T) *Box[T] { b.v = append(b.v, v); return b }
func (b *Box[T]) Has(v T) bool {
	for _, each := range b.v {
		if any(each) == any(v) {
			return true
		}
	}
	return false
}

func second[T any](a, b T) T                      { return b }
func all[T any](vs ...T) []T                      { return vs }
func pair[A, B any](a A, b B) (A, B)              { return a, b }
func apply[T any](f func(T) string, v T) string   { return f(v) }
func get[K comparable, V any](m map[K]V, key K) V { return m[key] }
func same[T comparable](a, b T) bool              { return a == b }
func first[T any](a T, rest ...T) T               { return a }
func fill[T any](n int, v T) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func show(n int, v any) { fmt.Printf("%d %T %v\n", n, v, v) }
func list(n int, vs []any) {
	fmt.Print(n)
	for _, v := range vs {
		fmt.Printf(" %T:%v", v, v)
	}
	fmt.Println()
}
func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	x := 5
	a := any(1)
	show(1, second(a, 2))
	show(2, second(a, 1+2))
	show(3, second(a, 2.5))
	show(4, second(a, 'x'))
	show(5, second(a, "s"))
	show(6, second(a, true))
	show(7, second(a, 1<<3))
	show(8, second(a, -1))
	show(9, second(a, (5)))
	show(10, second(a, k))
	show(11, second(a, kf))
	show(12, second(a, ks))
	show(13, second(a, kb))
	show(14, second(a, kr))
	show(15, second(a, kbig))
	show(16, second(a, kc))
	show(17, second(a, i2))
	show(18, second(a, 1e3))
	show(19, second(a, 'a'+1))
	show(20, second(a, "a"+"b"))
	show(21, second(a, 3 > 2))
	show(22, second(a, x > 2))
	show(23, second(a, math.Pi))
	show(24, second(a, math.MaxInt64))
	show(25, second(a, 7/2))
	show(26, second(a, 7/2.0))
	show(27, second(a, k*2+1))
	show(28, second(a, ks+"!"))
	show(29, second(a, !kb))
	show(30, second(a, x == 5 && kb))
	show(31, second(a, nil))
	show(32, second[any](1, 2))
	show(33, second[any](1.5, k+1))
	show(34, second(any("s"), 0x10))
	show(35, second(any(nil), 1.0))
	show(36, second(a, any(uint8(3))))
	show(37, second[any](a, Small(4)))
	show(38, first(a, 2, 2.5, "t", k, 1+1))
	list(39, all(a, 2, 2.5, 'c', "s", true, k, kf, 1<<2, x > 1, nil))
	list(40, all[any](1, 2.5, "x", k+1))
	p1, p2 := pair(a, 7/2)
	show(41, p1)
	show(42, p2)
	p3, p4 := pair(1+2, any(4))
	show(43, p3)
	show(44, p4)
	line(45, apply(func(v any) string { return fmt.Sprintf("%T", v) }, 1+2), apply(func(v any) string { return fmt.Sprintf("%T", v) }, 2.5),
		apply(func(v any) string { return fmt.Sprintf("%T", v) }, k), apply(func(v any) string { return fmt.Sprintf("%T", v) }, kb))
	m := map[any]string{3: "three", "ab": "str", true: "bool", 2.5: "float", 'x': "rune"}
	line(46, get(m, 1+2), get(m, "a"+"b"), get(m, 3 > 2), get(m, 2.5), get(m, 'x'), get(m, k-4), get(m, 5/2.0), len(get[any](m, int32(3))))
	line(47, same(a, 1), same(a, 2-1), same(a, 1.0), same(any(2.5), 5/2.0), same(any("ab"), "a"+"b"), same(any(true), kb), same(any('x'), 'x'), same(any(int32(1)), 1))
	vals := []any{3, "ab", true, 2.5, 'x', nil, int8(3)}
	line(48, slices.Contains(vals, 1+2), slices.Contains(vals, "ab"), slices.Contains(vals, true), slices.Contains(vals, 2.5), slices.Contains(vals, 'x'),
		slices.Contains(vals, 3), slices.Contains(vals, 3.0), slices.Contains(vals, nil), slices.Contains(vals, k-4))
	line(49, slices.Index(vals, "a"+"b"), slices.Index(vals, 5/2.0), slices.Index(vals, kb), slices.Index(vals, 9), slices.Index(vals, 'x'))
	list(50, slices.Insert(vals[:2:2], 1, 1+1, "z", 1.5))
	list(51, append(fill(2, any(nil)), fill[any](1, 7/2)...))
	b := &Box[any]{}
	b.Put(1).Put(1 + 2).Put(2.5).Put("s").Put(k).Put(x > 1)
	list(52, b.v)
	line(53, b.Has(3), b.Has(1+2), b.Has(3.0), b.Has("s"), b.Has(true), b.Has(int8(1)))
	keys := slices.Collect(maps.Keys(map[any]int{1 + 2: 1}))
	list(54, keys)

	// Integer arithmetic of constants beside floats.
	fs := []float64{3, 3.5, 1, 4, 2, 4.5, 48, -3}
	line(60, slices.Contains(fs, 7/2), slices.Contains(fs, 7/2.0), slices.Contains(fs, 7.0/2), slices.Contains(fs, 7%4+0), slices.Contains(fs, 1<<2), slices.Contains(fs, 6&3))
	line(61, slices.Index(fs, 7/2*1.5), slices.Index(fs, 7/2+0.5), slices.Index(fs, 1/2+3.5), slices.Index(fs, 'a'/2), slices.Index(fs, -7/2), slices.Index(fs, k/2), slices.Index(fs, kf/2))
	line(62, slices.Index(fs, 7|0), slices.Index(fs, 6^7), slices.Index(fs, 7&^3), slices.Index(fs, ^(-5)), slices.Index(fs, (7/2)), slices.Index(fs, -(7/2)), slices.Index(fs, +7/2))
	f32 := []float32{3, 3.5, 1}
	line(63, slices.Contains(f32, 7/2), slices.Contains(f32, 7/2.0), slices.Index(f32, 7%2), second(float32(0), 7/2), second(float32(0), 7/2.0))
	fd := []F{3, 3.5}
	line(64, slices.Contains(fd, 7/2), slices.Contains(fd, 7/2.0), second(F(0), 7/2), second(F(0), 1<<2))
	cs := []complex128{3, 3.5}
	line(65, slices.Contains(cs, 7/2), slices.Contains(cs, 7/2.0), second(complex64(0), 7/2), second(1i, 7/2.0))
	line(66, second(0.0, 7/2), second(0.0, 10000000000/3), second(0.0, kbig/3), second(0.0, 1<<40/3), second(0.0, 7/2/2), second(0.0, 7/(2/1)), second(0.0, 7.5/2))
	line(67, second(1.5, k/2), second(1.5, kf/2), second(1.5, i2/2), second(1.5, kr/2), second(1.5, k%4), second(1.5, k>>1), second(1.5, k/2.0))
	line(68, second(x, 7/2), second(int64(1), 7/2), second(uint8(1), 7/2), second(Small(1), 7/2), second(Name("n"), "a"+"b"), second("s", ks+"!"))
	line(69, max(1.5, 7/2), min(4.5, 7/2), math.Floor(7/2), math.Max(7/2, 1), float64(7/2), fs[7/2])
}
