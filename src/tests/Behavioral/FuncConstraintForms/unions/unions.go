// Package unions: a func type beside other types.
package unions

import "fmt"

type Num interface{ int | string | func() int }

func show[F int | func() int](f F) string {
	switch v := any(f).(type) {
	case int:
		return fmt.Sprint("int ", v)
	case func() int:
		return fmt.Sprint("func ", v())
	}
	return "?"
}
func id[F Num](f F) F                         { return f }
func pair[F Num](a, b F) []F                  { return []F{a, b} }
func list[F ~[]int | ~func() int](f F) string { return fmt.Sprintf("%T", f) }

type Box[F Num] struct{ v F }

func (b Box[F]) Get() F    { return b.v }
func zero[F Num]() F       { var z F; return z }
func ptr[F Num](p *F, f F) { *p = f }

type My func() int

func opt[T any, F func(T) | string](t T, f F) {
	switch g := any(f).(type) {
	case func(T):
		g(t)
	case string:
		fmt.Println(g, t)
	}
}

// Run runs it.
func Run() {
	fmt.Println(show(3), show(func() int { return 4 }))
	fmt.Println(id(5), id("s"), id(func() int { return 6 })())
	fmt.Println(len(pair(1, 2)), pair(func() int { return 1 }, func() int { return 9 })[1]())
	fmt.Println(list([]int{1}), list(My(nil)), list(func() int { return 0 }))
	fmt.Println(Box[int]{8}.Get(), Box[func() int]{func() int { return 10 }}.Get()())
	fmt.Println(zero[int](), zero[func() int]() == nil)
	var f func() int
	ptr(&f, func() int { return 11 })
	fmt.Println(f())
	opt(1, func(n int) { fmt.Println("n", n) })
	opt(true, "text")
}
