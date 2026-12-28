package main

import "fmt"

// T passed on by itself, and T with PT, from a function that has both: T takes a witness of its own constraint in each.

// counter's methods name the type itself; adder has the pointer method.
type counter[T any] interface {
	plus(int) T
	sum() int
}
type named interface{ name() string }
type adder[T any] interface {
	*T
	add(int) int
}

type tally struct{ a, b int }

func (t tally) plus(n int) tally { t.a += n; return t }
func (t tally) sum() int         { return t.a + 10*t.b }
func (t tally) name() string     { return fmt.Sprint("tally ", t.a) }
func (t *tally) add(n int) int   { t.b += n; return t.b }

type level int

func (l level) plus(n int) level { return l + level(n) }
func (l level) sum() int         { return int(l) }
func (l level) name() string     { return fmt.Sprint("level ", int(l)) }
func (l *level) add(n int) int   { *l += level(n); return int(*l) }

func total[T counter[T]](v ...T) int {
	n := 0
	for _, x := range v {
		n += x.sum()
	}
	return n
}
func step[T counter[T], P adder[T]](v T, n int) T { P(&v).add(n); return v.plus(1) }

// both hands T alone to total, and T with P to step.
func both[T counter[T], P adder[T]](v T) (int, int) {
	before := total(v, v)
	return before, step[T, P](v, 2).sum()
}

func title[T named](v T) string { return "<" + v.name() + ">" }
func grow[T named, P adder[T]](v T) string {
	P(&v).add(3)
	return title(v)
}
func titles[T named, P adder[T]](v T) string { return title(v) + grow[T, P](v) + v.name() }

func fresh[T named, P adder[T]]() (string, any) {
	var z T
	P(&z).add(1)
	return z.name(), z
}

func every[S ~[]T, T counter[T], P adder[T]](s S) (n int) {
	for i := range s {
		P(&s[i]).add(i + 1)
	}
	first, second := both[T, P](s[0])
	return total(s...) + first + second
}

type store[T counter[T], P adder[T]] struct {
	last T
	all  []T
}

func (s *store[T, P]) put(v T) int {
	s.last = step[T, P](v, 1)
	s.all = append(s.all, s.last)
	return total(s.all...)
}

func inline[T interface{ sum() int }, P interface {
	*T
	add(int) int
}](v T) int {
	return P(&v).add(4) + only(v)
}
func only[T interface{ sum() int }](v T) int { return v.sum() }

// The constraint of another interface, from a function with T alone and from one with both.
func sumOf[T interface{ sum() int }](v T) int { return v.sum() }
func alone[T counter[T]](v T) int             { return sumOf(v) + total(v, v.plus(1)) }
func beside[T counter[T], P adder[T]](v T) int {
	return sumOf(v) + step[T, P](v, 3).sum()
}

// T in a generic type, with no P.
type kept[T counter[T]] struct{ v T }

func (k kept[T]) twice() int { return total(k.v, k.v) }
func keep[T counter[T], P adder[T]](v T) int {
	k := kept[T]{v}
	return k.twice() + step[T, P](v, 1).sum()
}

func onward() {
	fmt.Println(both(tally{1, 2}))
	fmt.Println(both(level(5)))
	fmt.Println(titles(tally{1, 2}), titles(level(5)))
	fmt.Println(fresh[tally]())
	fmt.Println(fresh[level]())
	some := []tally{{1, 1}, {2, 2}}
	fmt.Println(every(some), some)
	fmt.Println(every([]level{3, 4}))
	var s store[tally, *tally]
	fmt.Println(s.put(tally{1, 1}), s.put(tally{2, 2}), s.last, s.all)
	fmt.Println(inline(tally{1, 1}), inline(level(2)))
	fmt.Println(alone(tally{1, 1}), alone(level(2)), beside(tally{1, 1}), beside(level(2)))
	fmt.Println(keep(tally{1, 1}), keep(level(2)))
}
