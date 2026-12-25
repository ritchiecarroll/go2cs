package main

import "fmt"

type pair[A, B any] struct {
	a A
	b B
}
type set[K ~[4]byte] struct {
	last K
	two  [2]K
	n    int
}
type wrap[K ~[4]byte] struct{ p pair[K, int] }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "stopped")
		}
	}()
	fmt.Println(name, f())
}

func zero[K ~[4]byte]() pair[K, int]   { var p pair[K, int]; return p }
func viaNew[K ~[4]byte]() pair[K, int] { return *new(pair[K, int]) }
func miss[K ~[4]byte]() pair[K, int]   { m := map[int]pair[K, int]{}; return m[1] }
func missOK[K ~[4]byte]() (pair[K, int], bool) {
	m := map[int]pair[K, int]{}
	v, ok := m[1]
	return v, ok
}
func named[K ~[4]byte]() (p pair[K, int])         { return }
func nested[K ~[4]byte]() pair[pair[K, int], int] { var p pair[pair[K, int], int]; return p }
func inArr[K ~[4]byte]() pair[[2]K, int]          { var p pair[[2]K, int]; return p }
func unnamed[K ~[4]byte]() struct{ p pair[K, int] } {
	var s struct{ p pair[K, int] }
	return s
}
func wrapped[K ~[4]byte]() wrap[K]    { var w wrap[K]; return w }
func (s set[K]) method() pair[K, int] { var p pair[K, int]; return p }

func bare[K ~[4]byte]() K            { var k K; return k }
func two[K ~[4]byte]() [2]K          { var k [2]K; return k }
func ownSet[K ~[4]byte]() set[K]     { var s set[K]; return s }
func newSet[K ~[4]byte]() set[K]     { return *new(set[K]) }
func part[K ~[4]byte]() pair[K, int] { return pair[K, int]{b: 1} }
func own[K ~[4]byte]() struct{ k K } { var s struct{ k K }; return s }

type N [4]byte

func main() {
	fmt.Println(bare[[4]byte](), two[[4]byte](), ownSet[[4]byte](), newSet[[4]byte](), part[[4]byte](), own[[4]byte]())
	try("var", func() string { p := zero[[4]byte](); return fmt.Sprint(p, len(p.a)) })
	try("new", func() string { return fmt.Sprint(viaNew[[4]byte]()) })
	try("miss", func() string { return fmt.Sprint(miss[[4]byte]()) })
	try("missOK", func() string { return fmt.Sprint(missOK[[4]byte]()) })
	try("named", func() string { return fmt.Sprint(named[[4]byte]()) })
	try("nested", func() string { return fmt.Sprint(nested[[4]byte]()) })
	try("inArr", func() string { return fmt.Sprint(inArr[[4]byte]()) })
	try("unnamed", func() string { return fmt.Sprint(unnamed[[4]byte]()) })
	try("wrap", func() string { return fmt.Sprint(wrapped[[4]byte]()) })
	try("method", func() string { return fmt.Sprint(set[[4]byte]{}.method()) })
	try("N", func() string { return fmt.Sprint(zero[N](), miss[N](), nested[N](), wrapped[N]()) })
}
