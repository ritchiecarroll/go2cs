package main

import "fmt"

// An index whose own type is a type parameter. Go names a number above the largest int as it is, with the length, and a
// negative one without it, and the type argument says which of the two an index is.
//
// The functions are kept out of their callers: inlined, the index is a constant there, and Go on arm64 names a constant index
// past 31 by a wrong number (caughtConst in main.go; seen on darwin/arm64, go1.26.12).

//go:noinline
func element[S ~[]E, E any, I uint | uint64 | int64](s S, i I) E { return s[i] }

//go:noinline
func elementOf[E any, I ~uint | ~uint64 | ~uintptr | ~uint8](s []E, i I) E { return s[i] }

//go:noinline
func elementAt[E any, I ~int8 | ~int64](s []E, i I) E { return s[i] }

//go:noinline
func ofArray[I ~int | ~uint64](a [3]int, i I) int { return a[i] }

//go:noinline
func behindPointer[I ~int | ~uint64](a *[3]int, i I) (int, *int) { return a[i], &a[i] }

//go:noinline
func ofText[T ~string | ~[]byte, I ~int | ~uint64](s T, i I) byte { return s[i] }

//go:noinline
func ofLiteral[I ~int | ~uint64](i I) byte { return "abc"[i] }

//go:noinline
func change[I ~int | ~uint64](s []int, i I, v int) *int {
	s[i] = v
	s[i]++

	return &s[i]
}

var calls int

func called() []int {
	calls++

	return []int{4, 5, 6}
}

//go:noinline
func ofCall[I ~int | ~uint64](i I) int { return called()[i+1] }

//go:noinline
func eachIndex[I ~int | ~uint64](what string, i I) {
	s := []int{1, 2, 3}
	caught(what+" array", func() { fmt.Println(ofArray([3]int{1, 2, 3}, i)) })
	caught(what+" pointer", func() { x, p := behindPointer(&[3]int{1, 2, 3}, i); fmt.Println(x, *p) })
	caught(what+" string", func() { fmt.Println(ofText("abc", i)) })
	caught(what+" bytes", func() { fmt.Println(ofText([]byte("abc"), i)) })
	caught(what+" literal", func() { fmt.Println(ofLiteral(i)) })
	caught(what+" change", func() { fmt.Println(*change(s, i, 9), s[1]) })
	caught(what+" call", func() { fmt.Println(ofCall(i)) })
	caught(what+" calls", func() { panic(calls) })
}

func indexes() {
	s := []string{"a", "b", "c"}
	caught("element uint64", func() { element(s, ^uint64(0)-10) })
	caught("element uint", func() { element(s, ^uint(0)-10) })
	caught("element int64", func() { element(s, int64(-11)) })
	caught("element past the end", func() { element(s, uint64(3)) })
	caught("element", func() { panic(element(s, uint64(2))) })
	caught("elementOf uint64", func() { elementOf(s, ^uint64(0)) })
	caught("elementOf u64", func() { elementOf(s, ^u64(0)-10) })
	caught("elementOf uintptr", func() { elementOf(s, ^uintptr(0)) })
	caught("elementOf uint8", func() { elementOf(s, uint8(255)) })
	caught("elementOf", func() { panic(elementOf(s, uint8(1))) })
	caught("elementAt int8", func() { elementAt(s, int8(-3)) })
	caught("elementAt int64", func() { elementAt(s, int64(1)<<40) })
	eachIndex("uint64", uint64(1))
	eachIndex("large uint64", ^uint64(0)-10)
	eachIndex("large u64", ^u64(0)-10)
	eachIndex("uint64 low bits", uint64(1)<<40)
	eachIndex("negative", -11)
}
