package main

import "fmt"

// Other term kinds beside a method.

// a: a union of two terms
type Num interface {
	~int | ~float64
	String() string
}

type Meters float64

func (m Meters) String() string { return fmt.Sprintf("%.1fm", float64(m)) }

type Count int

func (c Count) String() string { return fmt.Sprintf("%dx", int(c)) }

func double[T Num](t T) string { return (t + t).String() }

// b: a slice term
type Lener interface {
	~[]int
	Len() int
}

type Ints []int

func (s Ints) Len() int { return len(s) }

func total[T Lener](t T) int {
	n := t.Len()
	for _, v := range t {
		n += v
	}
	return n + len(t) + t[0]
}

// c: a string-or-bytes union beside a method
type Texty interface {
	~string | ~[]byte
	Name() string
}

type Word string

func (w Word) Name() string { return "word" }

type Raw []byte

func (r Raw) Name() string { return "raw" }

func size[T Texty](t T) string { return fmt.Sprint(t.Name(), len(t)) }

// d: a map term
type Table interface {
	~map[string]int
	Keys() int
}

type Dict map[string]int

func (d Dict) Keys() int { return len(d) }

func look[T Table](t T, k string) int { return t[k] + t.Keys() }

// e: a float term, with arithmetic and a conversion
type Scaler interface {
	~float64
	String() string
}

func half[T Scaler](t T) string { return (t / 2).String() + fmt.Sprint(float64(t)*2) }

// f: the int twin with more operators
type Leveler interface {
	~int
	String() string
}

func ops[T Leveler](t T) string {
	return fmt.Sprint(int(t<<1), int(t%3), t > 2, int(-t), float64(t)/2, t.String())
}

// g: two methods and a term
type Both interface {
	~int
	String() string
	Next() Count
}

func (c Count) Next() Count { return c + 1 }

func both[T Both](t T) string { return t.String() + t.Next().String() }

func main() {
	fmt.Println(double(Meters(1.5)), double(Count(2)))
	fmt.Println(total(Ints{1, 2, 3}))
	fmt.Println(size(Word("abc")), size(Raw("ab")))
	fmt.Println(look(Dict{"a": 5}, "a"))
	fmt.Println(half(Meters(3)))
	fmt.Println(ops(Count(-5)), ops(Count(7)))
	fmt.Println(both(Count(9)))
}
