package main

import "fmt"

type Integer interface {
	~int | ~int8 | ~int32 | ~int64 | ~uint | ~uint8
}

type size uint8
type names []string

// A length, a capacity and a size hint.
func iota1[T Integer](n T) []T {
	s := make([]T, n)
	for i := range s {
		s[i] = T(i)
	}
	return s
}

func buf[T Integer](n T) (int, int) {
	b := make([]byte, n, n+2)
	return len(b), cap(b)
}

func rows[T Integer](n T) [][2]int                    { return make([][2]int, n) }
func named[T Integer](n T) (names, []names)           { return make(names, n), make([]names, n, 2*n) }
func ch[T Integer](n T) int                           { return cap(make(chan int, n)) }
func hint[T Integer](n T) int                         { return len(make(map[int]int, n)) }
func mk[S ~[]E, E any, N Integer](n, c N) S           { return make(S, n, c) }
func mk64[S ~[]E, E any](n int64) S                   { return make(S, n) }
func mkMap[M ~map[K]V, K comparable, V any](n uint) M { return make(M, n) }

// An index.
func at[T Integer](s []int, i T) int                       { return s[i] }
func char[T Integer](s string, i T) byte                   { return s[i] }
func letter[T Integer](i T) byte                           { return "hello"[i] }
func addr[T Integer](s []int, a *[4]int, i T) (*int, *int) { return &s[i], &a[i] }

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	fmt.Println(iota1(3), iota1(uint8(4)), iota1(int64(2)), len(iota1(size(6))))
	fmt.Println(buf(3))
	fmt.Println(rows(uint(2)), ch(uint(5)), hint(int32(7)))
	a, b := named(int8(2))
	fmt.Println(len(a), len(b), cap(b))
	s := mk[[]string](2, 5)
	fmt.Println(len(s), cap(s), len(mk[[]int](size(3), 4)), len(mk64[names](3)), len(mkMap[map[int]int](4)))

	p, q := addr([]int{1, 2, 3}, &[4]int{5, 6, 7, 8}, uint8(2))
	*p++
	fmt.Println(*p, *q, at([]int{5, 6}, size(1)), char("abc", int64(2)), letter(int8(1)))

	try("length", func() { fmt.Println(buf(-1)) })
	try("int8 length", func() { fmt.Println(iota1(int8(-3))) })
	try("capacity", func() { mk[[]int](5, 2) })
	try("channel", func() { fmt.Println(ch(-1)) })
	try("slice index", func() { fmt.Println(at([]int{1}, 5)) })
	try("string index", func() { fmt.Println(char("abc", uint8(200))) })
	try("array index", func() { addr(make([]int, 9), &[4]int{}, 7) })
}
