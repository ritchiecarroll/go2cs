package main

import (
	"fmt"
	"strings"
)

type ConditionFunc func() (bool, error)

func poll(n int, c ConditionFunc, done chan struct{}) {
	ok, _ := c()
	fmt.Println(n, ok)
	close(done)
}

func run(f func(int) int, x int) { fmt.Println(f(x)) }

func isComparable[T comparable]() {}

func plain() {}

type S struct{}

func (S) M() {}

func check[K comparable]() { _ = isComparable[K] }

func blanks() {
	_ = plain
	_ = strings.ToUpper
	_ = S{}.M
	_ = isComparable[int]
	_, _ = plain, isComparable[string]
}

func main() {
	done := make(chan struct{})
	go poll(1, func() (bool, error) { return true, nil }, done)
	<-done
	defer run(func(i int) int { return i * 2 }, 4)
	go func() {}()
	check[string]()
	blanks()
}
