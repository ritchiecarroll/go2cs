package main

import "fmt"

var total = sum()

func sum() int {
	s := 0
	for _, v := range table {
		s += v
	}
	return s
}

var table = build()

func build() []int {
	fmt.Println("build table")
	return []int{1, 2, 3}
}

var (
	a = b + 1
	b = c * 2
	c = 5
)

var greeting = func() string { return prefix + "world" }()

const prefix = "hello "

var counter int

var x1 = next()
var x2 = next()

func next() int { counter++; return counter }

func main() {
	fmt.Println(total, a, b, c, greeting, x1, x2, counter)
}
