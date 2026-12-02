package main

import "fmt"

type Num int

func (n Num) Less(o Num) bool { return n < o }

type plain interface {
	~int
	Less(Num) bool
}

func addTerm[T ~int](a, b T) T { return a + b }

func addPlain[T plain](a, b T) T {
	if a.Less(Num(b)) || a < b {
		return a + b
	}
	return a
}

func main() {
	fmt.Println(addTerm(Num(1), Num(2)), addPlain(Num(1), Num(2)))
}
