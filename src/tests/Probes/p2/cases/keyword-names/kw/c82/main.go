package main

import "fmt"

// A constraint that mixes a type term with methods. The body uses both: the method, and the
// operations the term allows (len, indexing, range).

type triple interface {
	~[3]int
	lock(*string)
}

type Tri [3]int

func (t Tri) lock(s *string) { *s = fmt.Sprint("tri:", t[0]+t[1]+t[2]) }

func sumArray[T triple](v T) string {
	var s string
	v.lock(&s)
	total := 0
	for _, e := range v {
		total += e
	}
	return fmt.Sprint(s, " len=", len(v), " mid=", v[1], " total=", total)
}

type list interface {
	~[]int
	lock(*string)
}

type Ints []int

func (l Ints) lock(s *string) { *s = fmt.Sprint("ints:", len(l)) }

func sumSlice[T list](v T) string {
	var s string
	v.lock(&s)
	total := 0
	for i := 0; i < len(v); i++ {
		total += v[i]
	}
	return fmt.Sprint(s, " first=", v[0], " total=", total)
}

// Terms that share no operator and no golib surface, beside a method: the body can only call it.
type named interface {
	~struct{ n int } | ~[2]int
	Name() string
}

type Pair [2]int

func (p Pair) Name() string { return fmt.Sprint("pair", p[0], p[1]) }

type Box struct{ n int }

func (b Box) Name() string { return fmt.Sprint("box", b.n) }

func describe[T named](v T) string { return "<" + v.Name() + ">" }

// An inline constraint whose method names the type parameter: the lift is declared over T, so it
// already reads `same_T<T>`.
func (p Pair) event(q Pair) bool { return p == q }

func (b Box) event(c Box) bool { return b.n == c.n }

func same[T interface {
	~struct{ n int } | ~[2]int
	event(T) bool
}](a, b T) bool {
	return a.event(b)
}

// One term beside such a method keeps the term's surface too.
func twins[T interface {
	~[2]int
	event(T) bool
}](v T) bool {
	return v.event(v) && len(v) == 2 && v[0] == v[1]
}

// A method naming ANOTHER type parameter: the lift is declared over that one (`keyOf_T<K>`).
func (p Pair) checked() int    { return p[0] }
func (b Box) checked() string  { return fmt.Sprint(b.n) }
func (p Pair) With(k int) Pair { return Pair{p[1], k} }
func (b Box) With(k int) Box   { return Box{b.n + k} }

func keyOf[K comparable, T interface {
	~struct{ n int } | ~[2]int
	checked() K
}](v T) K {
	return v.checked()
}

func with[K any, T interface {
	~struct{ n int } | ~[2]int
	With(K) T
}](v T, k K) T {
	return v.With(k)
}

func keyOne[K comparable, T interface {
	~[2]int
	checked() K
}](v T) (K, int) {
	return v.checked(), len(v)
}

// The same lift on a generic type, recorded where the type is instantiated.
type holder[K comparable, T interface {
	~[2]int
	checked() K
}] struct{ v T }

func (h holder[K, T]) key() K { return h.v.checked() }

func main() {
	fmt.Println(sumArray(Tri{1, 2, 3}))
	fmt.Println(sumSlice(Ints{4, 5, 6, 7}))
	fmt.Println(describe(Pair{8, 9}))
	fmt.Println(describe(Box{10}))
	fmt.Println(same(Pair{1, 2}, Pair{1, 2}), same(Box{3}, Box{4}), twins(Pair{5, 5}), twins(Pair{5, 6}))
	fmt.Println(keyOf[int](Pair{1, 2}), keyOf[string](Box{3}))
	fmt.Println(with(Pair{2, 3}, 4), with(Box{1}, 1))
	fmt.Println(keyOne[int](Pair{7, 8}))
	fmt.Println(holder[int, Pair]{Pair{9, 1}}.key())
}
