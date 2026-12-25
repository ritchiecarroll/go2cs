package main

import (
	"fmt"
	"slices"
)

// An untyped constant beside a typed argument takes the type Go infers from the typed one, in any form: an expression, a
// negation, parentheses, a named string constant; so does the untyped bool of a comparison. C# infers from the constant's
// own type as well: beside a type defined over uint8 it took int32 without a message, and the value no longer wrapped.
type (
	small uint8
	wide  uint64
	label string
	flag  bool
)

const (
	prefix = "p"
	most   = 200
)

type cell[T any] struct{ v T }

func (c *cell[T]) set(v T) *cell[T] { c.v = v; return c }

func second[T any](a, b T) T                   { return b }
func last[T any](a T, more ...T) T             { return more[len(more)-1] }
func grow[S ~[]T, T any](s S, v T) S           { return append(s, v) }
func through[T any](p *T, v T) T               { *p = v; return *p }
func called[T any](f func(T) T, v T) T         { return f(v) }
func value[K comparable, V any](k K, a, b V) V { return b }

func typed(name string, vs ...any) {
	fmt.Print(name)
	for _, v := range vs {
		fmt.Printf(" %T=%v", v, v)
	}
	fmt.Println()
}

func typedArguments() {
	const local = 3
	n := 4
	s := small(5)

	wraps := second(s, 200+50)
	wraps += 10
	typed("defined over uint8:", wraps, second(s, 1+2), second(1+2, s), second(s, (3)), second(s, -(-3)), second(s, 1<<3), second(s, 'a'+1), second(s, most+1), second(s, local+1))
	typed("shapes:", last(s, 1, 1+2), grow([]small{1}, most+1), through(&s, 2*3), called(func(v small) small { return v + 1 }, 200+55), value("k", s, 1+1), (&cell[small]{}).set(1+2).v)
	typed("other widths:", second(wide(1), 1<<40+1), second(uint32(1), most*2), second(uint(1), 1+2), second(uint8(1), 2*3), second(uintptr(1), 1<<4), grow([]float32{1}, 1<<3))
	typed("strings:", second(label("a"), prefix), second(label("a"), prefix+"x"), second("a"+prefix, label("b")), second(label("a"), ("q")))
	typed("bools:", second(flag(true), n > 2), second(n < 2, flag(true)), second(flag(true), !(n > 2) || n == 4), second(flag(false), true && 1 < 2))
	typed("slices:", slices.Index([]small{1, 3}, 1+2), slices.Contains([]label{"pq"}, prefix+"q"), slices.Insert([]small{1}, 0, most+1, 2*3))
	typed("as they were:", second(1, 1+2), second(int64(1), 1+2), second(1.5, 1+2), second("a", prefix+"b"), second(n > 2, n < 2), second('a', 'a'+1))
}
