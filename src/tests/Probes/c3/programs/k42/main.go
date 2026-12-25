package main

import "fmt"

type Integer interface {
	~int | ~int8 | ~int32 | ~int64 | ~uint | ~uint8
}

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

func ch[T Integer](n T) int                       { return cap(make(chan int, n)) }
func mp[T Integer](n T) int                       { return len(make(map[int]int, n)) }
func at[T Integer](s []int, i T) int              { return s[i] }
func sl[T Integer](s []int, i, j T) []int         { return s[i:j] }
func arr[T Integer](i T) int                      { a := [4]int{1, 2, 3, 4}; return a[i] }
func str[T Integer](s string, i T) (byte, string) { return s[i], s[i:] }

func main() {
	fmt.Println(iota1(3), iota1(uint8(4)), iota1(int64(2)))
	fmt.Println(buf(3))
	fmt.Println(ch(uint(5)), mp(int32(7)))
	fmt.Println(at([]int{5, 6, 7}, uint8(2)), sl([]int{5, 6, 7}, int8(1), 3), arr(int64(3)))
	fmt.Println(str("hello", int32(2)))
}

func mk[S ~[]E, E any, N Integer](n, c N) S { return make(S, n, c) }

type size uint8

func rows[T Integer](n T) [][2]int { return make([][2]int, n) }

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func sum[T Integer](n T) (t T) {
	for i := T(0); i < n; i++ {
		t += i
	}
	return t
}

func init() {
	s := mk[[]string](2, 5)
	fmt.Println(len(s), cap(s))
	fmt.Println(len(mk[[]int](size(3), size(4))), rows(uint(2)), len(iota1(size(6))))
	try("neg", func() { fmt.Println(buf(-1)) })
	try("neg8", func() { fmt.Println(iota1(int8(-3))) })
	try("chan", func() { fmt.Println(ch(-1)) })
	try("at", func() { fmt.Println(at([]int{1}, 5)) })
	try("cap", func() { mk[[]int](5, 2) })
	fmt.Println(sum(4), sum(uint8(5)), sum(size(3)))
}

func addr[T Integer](s []int, a *[4]int, i T) (*int, *int) { return &s[i], &a[i] }
func litb[T Integer](i T) byte                             { return "hello"[i] }
func s64[S ~[]E, E any](n int64) S                         { return make(S, n) }
func m64[M ~map[K]V, K comparable, V any](n uint) M        { return make(M, n) }
func named[T Integer](n T) (names, []names)                { return make(names, n), make([]names, n, 2*n) }

type names []string

func init() {
	p, q := addr([]int{1, 2, 3}, &[4]int{5, 6, 7, 8}, uint8(2))
	fmt.Println(*p, *q, litb(int8(1)), len(s64[[]int](3)), len(m64[map[int]int](4)))
	a, b := named(int8(2))
	fmt.Println(len(a), len(b), cap(b))
	try("str", func() { fmt.Println(str("abc", 7)) })
}
