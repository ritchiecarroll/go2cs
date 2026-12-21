package main

import "fmt"

// PT passed on to a generic function whose constraint is satisfied by PT's own without being it or one it embeds.

// l. Two inline constraints spelled the same: one type in Go, two lifts in C#.
func inlineSet[T any, PT interface {
	*T
	Set(string)
}](p PT, s string) {
	p.Set(s)
}

func InlineForward[T any, PT interface {
	*T
	Set(string)
}](s string) T {
	var v T
	inlineSet[T, PT](&v, s)
	return v
}

// m. A wider named constraint that lists the narrower one's methods without embedding it: SetGetter[T] to Setter[T],
// and a method whose signature carries T, Keeper[T] to Stamper[T].
func CoverForward[T any, PT SetGetter[T]](s string) string {
	var v T
	setOne[T, PT](&v, s)
	return PT(&v).Get()
}

type Stamp struct{ n, keeps int }

func (s *Stamp) Keep(o Stamp) Stamp { s.keeps++; s.n += o.n; return *s }
func (s *Stamp) Set(x string)       { s.n = len(x) }

type Keeper[T any] interface {
	*T
	Keep(T) T
}

type Stamper[T any] interface {
	*T
	Set(string)
	Keep(T) T
}

func keepTwice[T any, PT Keeper[T]](p PT, o T) T {
	p.Keep(o)
	return p.Keep(o)
}

func StampForward[T any, PT Stamper[T]](s string, o T) T {
	var v T
	PT(&v).Set(s)
	return keepTwice[T, PT](&v, o)
}

func forwards() {
	fmt.Println(InlineForward[Label]("forward"))
	fmt.Println(CoverForward[Tally]("cover"))
	fmt.Println(StampForward[Stamp]("abc", Stamp{n: 10}))
}
