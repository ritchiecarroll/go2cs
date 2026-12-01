package main

import "fmt"

var kept []int

func keep(xs ...int)          { kept = xs }
func write(xs ...int)         { xs[0] = 400 }
func tag(s string, xs ...int) { xs[1] = 500; fmt.Println(s) }

type T struct{}

func (T) m(xs ...int) { xs[2] = 600 }

func deferred() []int {
	s := []int{1, 2, 3}
	defer keep(s...)
	defer write(s...)
	defer tag("tag", s...)
	defer T{}.m(s...)
	return s
}

func gone() []int {
	s := []int{1, 2, 3}
	done := make(chan bool)
	go func() { <-done }()
	go write(s...)
	done <- true
	for s[0] != 400 {
	}
	return s
}

func main() {
	s := deferred()
	fmt.Println("deferred", s)
	kept[0] = 10
	fmt.Println("deferred keep", s)
	fmt.Println("go", gone())
}
