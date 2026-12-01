package main

import "fmt"

type Ints []int

func (s Ints) Len() int { return len(s) }

type Word string

func (w Word) Name() string { return "word" }

type Dict map[string]int

type Count int

func (c Count) String() string { return fmt.Sprintf("%dx", int(c)) }

// methodless twins of the slice, string-or-bytes and map terms
func total[T ~[]int](t T) int {
	n := 0
	for _, v := range t {
		n += v
	}
	return n + len(t) + t[0]
}

func size[T ~string | ~[]byte](t T) int { return len(t) }

func look[T ~map[string]int](t T, k string) int { return t[k] }

// an int set, methodless: conversions out
func conv[T ~int](t T) string { return fmt.Sprint(float64(t)/2, int(t<<1), int(-t)) }

// a constraint that is a plain alias of a term-only constraint
type Number interface{ ~int | ~float64 }
type N2 = Number

func add[T N2](a, b T) T { return a + b }

// a method-only constraint, its T assigned to another interface
type Namer interface{ Name() string }

func asStringer[T Namer](t T) string {
	var a any = t
	_ = a
	var n Namer = t
	return n.Name()
}

func main() {
	fmt.Println(total(Ints{1, 2, 3}), size(Word("abc")), look(Dict{"a": 5}, "a"))
	fmt.Println(conv(Count(-5)), add(Count(1), Count(2)), asStringer(Word("w")))
}
