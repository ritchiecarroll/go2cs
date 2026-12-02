package main

import "fmt"

// A constraint that mixes a type term with methods. The body uses both: the method, and the
// operations the term allows (len, indexing, range).

type triple interface {
	~[3]int
	Put(*string)
}

type Tri [3]int

func (t Tri) Put(s *string) { *s = fmt.Sprint("tri:", t[0]+t[1]+t[2]) }

func sumArray[T triple](v T) string {
	var s string
	v.Put(&s)
	total := 0
	for _, e := range v {
		total += e
	}
	return fmt.Sprint(s, " len=", len(v), " mid=", v[1], " total=", total)
}

type list interface {
	~[]int
	Put(*string)
}

type Ints []int

func (l Ints) Put(s *string) { *s = fmt.Sprint("ints:", len(l)) }

func sumSlice[T list](v T) string {
	var s string
	v.Put(&s)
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
func (p Pair) Same(q Pair) bool { return p == q }

func (b Box) Same(c Box) bool { return b.n == c.n }

func same[T interface {
	~struct{ n int } | ~[2]int
	Same(T) bool
}](a, b T) bool {
	return a.Same(b)
}

// One term beside such a method keeps the term's surface too.
func twins[T interface {
	~[2]int
	Same(T) bool
}](v T) bool {
	return v.Same(v) && len(v) == 2 && v[0] == v[1]
}

func main() {
	fmt.Println(sumArray(Tri{1, 2, 3}))
	fmt.Println(sumSlice(Ints{4, 5, 6, 7}))
	fmt.Println(describe(Pair{8, 9}))
	fmt.Println(describe(Box{10}))
	fmt.Println(same(Pair{1, 2}, Pair{1, 2}), same(Box{3}, Box{4}), twins(Pair{5, 5}), twins(Pair{5, 6}))
}
