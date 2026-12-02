package main

import "fmt"

type Pair [2]int

func (p Pair) Key() string        { return fmt.Sprint(p[0]) }
func (p Pair) With(k string) Pair { return Pair{len(k), p[1]} }
func (p Pair) Name() string       { return "pair" }

type Box struct{ n int }

func (b Box) Key() string       { return fmt.Sprint(b.n) }
func (b Box) With(k string) Box { return Box{len(k)} }
func (b Box) Name() string      { return "box" }

// The inline constraint names another type parameter, not its own.
func keyOf[K comparable, T interface {
	~struct{ n int } | ~[2]int
	Key() K
}](v T) K {
	return v.Key()
}

// It names both.
func with[K any, T interface {
	~struct{ n int } | ~[2]int
	With(K) T
}](v T, k K) T {
	return v.With(k)
}

// One term, another parameter.
func keyOne[K comparable, T interface {
	~[2]int
	Key() K
}](v T) (K, int) {
	return v.Key(), len(v)
}

// Methods only, another parameter; and none named.
func keyM[K comparable, T interface{ Key() K }](v T) K { return v.Key() }
func nameOf[T interface {
	~struct{ n int } | ~[2]int
	Name() string
}](v T) string {
	return v.Name()
}

func main() {
	fmt.Println(keyOf[string](Pair{1, 2}), keyOf[string](Box{3}))
	fmt.Println(with(Pair{1, 2}, "abc"), with(Box{3}, "ab"))
	fmt.Println(keyOne[string](Pair{7, 8}))
	fmt.Println(keyM[string](Box{9}), nameOf(Pair{}), nameOf(Box{}))
}
