package main

import "fmt"

type TypedLimiter[T any] interface{ When(item T) int }

type Limiter TypedLimiter[any]

type fixed struct{ n int }

func (f fixed) When(item any) int { return f.n }

func use(l Limiter) int { return l.When("x") }

func main() {
	var l Limiter = fixed{3}
	var t TypedLimiter[any] = l
	fmt.Println(use(l), t.When(1), use(t))
}
