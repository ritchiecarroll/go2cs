package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
)

type (
	Small uint8
	Wide  uint64
	Name  string
	Flag  bool
	Dur   int64
	Lst   []Small
	Fn    func() Small
	Alias = Small
)

const (
	pre       = "p"
	big       = 200
	tS  Small = 9
)

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T) *Box[T]             { b.v = v; return b }
func (b Box[T]) Or(v, w T) T                  { return w }
func mk[T any](v T, w T) Box[T]               { return Box[T]{w} }
func two[T any](a, b T) T                     { return b }
func three[K comparable, V any](k K, a, b V) map[K]V { return map[K]V{k: b} }
func fst[T any](a T, f func(T) T, b T) T      { return f(b) }
func ch[T any](c chan T, v T) T               { c <- v; return <-c }
func arr[T any](a [2]T, v T) T                { a[0] = v; return a[0] }
func bx[T any](b Box[T], v T) T               { return v }
func ord[T cmp.Ordered](a, b T) T             { return max(a, b) }
func opt[T any](a T, opts ...T) (T, int)      { return append(opts, a)[0], len(opts) }

func p(vs ...any) {
	for _, v := range vs {
		fmt.Printf("%T=%v ", v, v)
	}
	fmt.Println()
}

func generic[T ~uint8 | ~uint16](x T) T { return two(x, 1+2) + two(x, big-100) }

func main() {
	const loc = 3
	const locS = "l"
	const typed Small = 7
	n := 4
	s := Small(5)
	x := two(s, 200+50)
	x += 10
	p(x, two(s, loc), two(s, loc+1), two(s, typed), two(s, typed+1), two(s, tS+1), two(s, -(-3)), two(s, ^255&15))
	p(two(Name("a"), pre), two(Name("a"), pre+"x"), two(Name("a"), locS), two(Name("a"), locS+pre), two(pre, Name("b")), two(Name("a"), Name("q")+pre))
	p(two(Flag(true), n > 2), two(Flag(true), n > 2 && n < 3), two(Flag(true), !(n > 2)), two(n > 2, Flag(false)), two(Flag(false), true && 1 < 2))
	p((&Box[Small]{}).Set(1+2).v, Box[Wide]{}.Or(1<<3, big*2), Box[Name]{}.Or("a", pre+"b"), Box[Flag]{}.Or(n > 1, n < 1))
	p(mk(s, 1+2), mk(Name("a"), pre+"b"), mk(Flag(true), n > 2), mk(Wide(1), 1<<40+1), mk(uint8(1), 2*3))
	p(three("k", s, 1+2), three(1+2, Name("v"), pre+"w"), three(n > 2, Flag(true), n < 2), three(pre+"k", 1.5, 2*3))
	p(fst(s, func(v Small) Small { return v + 1 }, 200+55), ch(make(chan Wide, 1), 2*big), arr([2]Small{}, big+1), bx(Box[Name]{}, "b"+pre), bx(Box[Flag]{}, n == 4))
	p(ord(s, 3*4), ord(Name("a"), pre+""), ord(uint16(3), big*3), ord(float32(1), 1<<3), ord(Dur(3), 60*60))
	a, b := opt(s, 1+2, big+1)
	p(a, b)
	p(slices.Index([]Small{1, 3}, 1+2), slices.Contains(Lst{250}, big+50), slices.Contains([]Name{"pq"}, pre+"q"), slices.Contains([]Flag{true}, n > 2), slices.Insert([]Small{1}, 0, big+1, 2*3))
	p(slices.Repeat([]Small{1}, 1+1), cmp.Compare(s, 2*3), cmp.Or(Small(0), 1+2), cmp.Or(Name(""), pre+"z"), min(s, 2+1), max(s, big+1))
	m := map[Name]Small{"a": 1}
	p(maps.Collect(maps.All(m)), len(append([]Small{}, 1+2, big+1)), append([]Name{}, pre+"x", "y"), append([]Flag{}, n > 2))
	var f Fn = func() Small { return 1 + 2 }
	p(two(f(), big+4), generic(s), generic(uint16(300)), two(Alias(1), 2+3), two[Small](1+2, s), two[Name]("a", pre+"b"))
	p(two(uint(1), 1+2), two(uint32(1), big*2), two(uintptr(1), 1<<4), two(int8(1), -(5)), two(byte('a'), 'a'+1), two('a', 'a'+1), two(1, 1+2), two(1.5, 1+2), two("a", pre+"b"), two(n > 2, n < 2))
	var u atomic.Uint32
	u.Store(1 + 2)
	var e any = two(s, 1+2)
	_, ok := e.(Small)
	p(u.Load(), ok)
}
