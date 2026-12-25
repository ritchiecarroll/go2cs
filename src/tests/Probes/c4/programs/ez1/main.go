package main

import "fmt"

type S[E any] struct {
	a [3]E
	n int
}

type Q struct {
	a [3][2]int
	n int
}

type U[E any] struct {
	e E
	n int
}

type I[E any] struct {
	s S[E]
	k int
}

func mk[E any](n int) S[E] { return S[E]{n: n} }

func get[E any](s S[E], i int) E { return s.a[i] }

func (s *S[E]) put(i int, e E) { s.a[i] = e }

func try(k int, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, "panic:", r)
		}
	}()
	f()
}

func main() {
	try(1, func() { s := S[[2]int]{n: 1}; fmt.Println(1, s, len(s.a[0])) })
	try(2, func() { s := S[[2]int]{n: 1}; s.a[0][1] = 5; fmt.Println(2, s) })
	try(3, func() { s := mk[[2]int](3); s.a[1][1] = 5; fmt.Println(3, s) })
	try(4, func() { var s S[[2]int]; s.a[1][1] = 5; fmt.Println(4, s) })
	try(5, func() { s := S[[2]int]{}; s.a[1][1] = 5; fmt.Println(5, s) })
	try(6, func() { s := new(S[[2]int]); s.a[1][1] = 5; fmt.Println(6, *s) })
	try(7, func() { s := &S[[2]int]{n: 7}; s.a[1][1] = 5; fmt.Println(7, *s) })
	try(8, func() { s := []S[[2]int]{{n: 8}, {}}; s[0].a[1][1] = 5; fmt.Println(8, s) })
	try(9, func() { s := Q{n: 9}; s.a[1][1] = 5; fmt.Println(9, s) })
	try(10, func() { s := U[[2]int]{n: 10}; s.e[1] = 5; fmt.Println(10, s) })
	try(11, func() { s := I[[2]int]{k: 11}; s.s.a[1][1] = 5; fmt.Println(11, s) })
	try(12, func() { s := I[[2]int]{s: S[[2]int]{n: 1}}; s.s.a[1][1] = 5; fmt.Println(12, s) })
	try(13, func() { a, b := S[[2]int]{n: 1}, S[[2]int]{}; b.n = 1; fmt.Println(13, a == b) })
	try(14, func() { s := S[[2]int]{n: 1}; fmt.Println(14, get(s, 2)) })
	try(15, func() { s := S[Q]{n: 1}; s.a[1].a[1][1] = 5; fmt.Println(15, s) })
	try(16, func() { s := S[[2][2]int]{n: 1}; s.a[1][1][1] = 5; fmt.Println(16, s) })
	try(17, func() { s := S[[2]int]{a: [3][2]int{1: {1, 2}}}; s.a[0][1] = 5; fmt.Println(17, s) })
	try(18, func() { s := S[[2]int]{n: 1}; for _, v := range s.a { fmt.Print(len(v), " ") }; fmt.Println(18) })
	try(19, func() { s := struct{ a [3][2]int; n int }{n: 1}; s.a[1][1] = 5; fmt.Println(19, s) })
	try(20, func() { s := S[[2]int]{n: 1}; s.put(1, [2]int{7, 8}); fmt.Println(20, s) })
}
