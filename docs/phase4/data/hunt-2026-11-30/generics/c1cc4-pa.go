package main

import "fmt"

type Num int

func (n Num) Less(o Num) bool { return n < o }

type Word string

func (w Word) Eq(o Word) bool { return w == o }

type lesser[T any] interface {
	~int
	Less(T) bool
}

func maxOf[T lesser[T]](a, b T) T {
	if a.Less(b) || a < b {
		return b + 1
	}
	return a
}

func sumInline[T interface {
	~int
	Less(T) bool
}](a, b T) T {
	if a.Less(b) {
		return a + b
	}
	return a - b
}

func cat[T interface {
	~string
	Eq(T) bool
}](a, b T) (T, int) {
	if a.Eq(b) {
		return a, len(a)
	}
	return a + b, len(a + b)
}

type box[T lesser[T]] struct{ v T }

func (b box[T]) bump() T { return b.v + 2 }

func main() {
	fmt.Println(maxOf(Num(3), Num(4)), sumInline(Num(1), Num(2)), sumInline(Num(5), Num(2)))
	fmt.Println(cat(Word("a"), Word("b")))
	fmt.Println(box[Num]{7}.bump())
}
