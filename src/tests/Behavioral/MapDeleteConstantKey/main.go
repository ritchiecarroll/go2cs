// A constant key of delete, over every kind of key: of an unsigned type, `delete(m, 2)` over map[uint64]int did not build (CS0411)
package main

import (
	"errors"
	"fmt"
	"time"
)

type set map[uint64]int
type color uint8
type name string
type ratio float32
type level int
type byColor map[color]string

const (
	untyped        = 2
	typed   uint64 = 3
	big            = 1 << 40
	letter         = 'b'
	label          = "l"
	green   color  = 2
	half           = 0.5
)

type point struct{ x, y int }

type stringer interface{ String() string }

func (l level) String() string { return "level" }

var errGone = errors.New("gone")

func drop[K comparable, V any](m map[K]V, k K) int { delete(m, k); return len(m) }

func dropOne[K ~uint8 | ~uint64, V any](m map[K]V) int { delete(m, 1); return len(m) }

func main() {
	u := map[uint64]int{1: 1, 2: 2, 3: 3, big: 4, 98: 5, 9: 6}
	delete(u, 1)
	delete(u, untyped)
	delete(u, typed)
	delete(u, big)
	delete(u, letter)
	delete(u, 3*3)
	fmt.Println(u)
	s := set{1: 1, 7: 7}
	delete(s, 7)
	c := byColor{1: "a", 2: "b", 3: "c"}
	delete(c, 1)
	delete(c, green)
	delete(c, untyped+1)
	fmt.Println(s, c)
	i8, u8, i16, u32, up := map[int8]bool{-1: true}, map[byte]bool{'a': true, 7: true}, map[int16]bool{-5: true}, map[uint32]bool{0xffffffff: true}, map[uintptr]bool{0: true}
	delete(i8, -1)
	delete(u8, 'a')
	delete(u8, 7)
	delete(i16, -5)
	delete(u32, 0xffffffff)
	delete(up, 0)
	fmt.Println(len(i8), len(u8), len(i16), len(u32), len(up))
	i, i32, i64, r := map[int]bool{1: true, 2: true, big: true}, map[int32]bool{1: true, 2: true}, map[int64]bool{1: true, 2: true, big: true}, map[rune]bool{'a': true, 'b': true}
	delete(i, 1)
	delete(i, untyped)
	delete(i, big)
	delete(i32, 1)
	delete(i32, untyped)
	delete(i64, 1)
	delete(i64, untyped)
	delete(i64, big)
	delete(r, 'a')
	delete(r, letter)
	fmt.Println(len(i), len(i32), len(i64), len(r))
	l, d, w := map[level]bool{1: true, 2: true}, map[time.Duration]bool{1: true, time.Second: true}, map[time.Weekday]bool{0: true, time.Monday: true}
	delete(l, 1)
	delete(l, untyped)
	delete(d, 1)
	delete(d, time.Second)
	delete(w, 0)
	delete(w, time.Monday)
	fmt.Println(len(l), len(d), len(w))
	f32, f64, ra, cx := map[float32]bool{1: true, 0.5: true}, map[float64]bool{1: true, 0.5: true, 2: true}, map[ratio]bool{1: true, 0.5: true}, map[complex128]bool{1: true, 2i: true}
	delete(f32, 1)
	delete(f32, half)
	delete(f64, 1)
	delete(f64, half)
	delete(f64, untyped)
	delete(ra, 1)
	delete(ra, half)
	delete(cx, 1)
	delete(cx, 2i)
	fmt.Println(len(f32), len(f64), len(ra), len(cx))
	st, nm, b := map[string]bool{"a": true, "l": true, "al": true}, map[name]bool{"a": true, "l": true, "al": true}, map[bool]bool{true: true, false: true}
	delete(st, "a")
	delete(st, label)
	delete(st, "a"+label)
	delete(nm, "a")
	delete(nm, label)
	delete(nm, "a"+label)
	delete(b, true)
	delete(b, 1 > 2)
	fmt.Println(len(st), len(nm), len(b))
	a := map[any]int{1: 1, 2: 2, 'b': 3, 0.5: 4, "l": 5, uint64(3): 6, true: 7, nil: 8, big: 9, color(1): 10}
	delete(a, 1)
	delete(a, untyped)
	delete(a, letter)
	delete(a, half)
	delete(a, label)
	delete(a, typed)
	delete(a, true)
	delete(a, nil)
	delete(a, big)
	delete(a, color(1))
	fmt.Println(a)
	p, q := &point{1, 2}, map[*point]bool{nil: true}
	q[p] = true
	delete(q, nil)
	delete(q, p)
	e, sr, pt, ar := map[error]bool{errGone: true, nil: true}, map[stringer]bool{level(1): true, nil: true}, map[point]bool{{1, 2}: true}, map[[2]int]bool{{1, 2}: true}
	delete(e, errGone)
	delete(e, nil)
	delete(sr, level(1))
	delete(sr, nil)
	delete(pt, point{1, 2})
	delete(ar, [2]int{1, 2})
	fmt.Println(len(q), len(e), len(sr), len(pt), len(ar))
	fmt.Println(drop(map[uint64]int{1: 1}, 1), drop(map[color]int{1: 1}, 1), dropOne(map[uint64]int{1: 1}), dropOne(map[color]int{1: 1}))
	for k := range u {
		delete(u, k)
	}
	defer func() { fmt.Println(len(i64)) }()
	i64[5] = true
	defer delete(i64, 5)
}
