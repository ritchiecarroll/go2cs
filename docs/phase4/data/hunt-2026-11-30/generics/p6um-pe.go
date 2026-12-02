package main

import "fmt"

type Pair [2]int

func (p Pair) Equal(q Pair) bool { return p == q }
func (p Pair) Twice() Pair       { return Pair{p[0] * 2, p[1] * 2} }

type Box struct{ n int }

func (b Box) Equal(c Box) bool { return b == c }
func (b Box) Twice() Box       { return Box{b.n * 2} }

// An inline constraint whose method names the type parameter.
func inlineSelf[T interface {
	~struct{ n int } | ~[2]int
	Equal(T) bool
}](a, b T) bool {
	return a.Equal(b)
}

// A named generic constraint closed over the type parameter.
type eq[T any] interface {
	~struct{ n int } | ~[2]int
	Equal(T) bool
}

func namedSelf[T eq[T]](a, b T) bool { return a.Equal(b) }

// A method that returns the type parameter.
func twice[T interface {
	~struct{ n int } | ~[2]int
	Twice() T
}](v T) T {
	return v.Twice().Twice()
}

// One term beside a self-naming method (class C's shape), for contrast.
func oneSelf[T interface {
	~[2]int
	Equal(T) bool
}](a, b T) bool {
	return a.Equal(b) && a[0] == b[0]
}

func main() {
	fmt.Println(inlineSelf(Pair{1, 2}, Pair{1, 2}), inlineSelf(Box{1}, Box{2}))
	fmt.Println(namedSelf(Pair{1, 2}, Pair{1, 3}), namedSelf(Box{4}, Box{4}))
	fmt.Println(twice(Pair{1, 2}), twice(Box{3}))
	fmt.Println(oneSelf(Pair{5, 6}, Pair{5, 6}))
}

// A methods-only inline constraint that names the type parameter, for contrast.
func methodsSelf[T interface{ Equal(T) bool }](a, b T) bool { return a.Equal(b) }

// The named generic twin of it.
type equaler[T any] interface{ Equal(T) bool }

func methodsNamed[T equaler[T]](a, b T) bool { return a.Equal(b) }

func init() {
	fmt.Println(methodsSelf(Pair{1, 2}, Pair{1, 2}), methodsNamed(Box{1}, Box{2}))
}
