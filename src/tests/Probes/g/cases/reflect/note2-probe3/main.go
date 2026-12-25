package main

import "fmt"

type Getter interface{ Get() int }

func main() {
	type Int32 struct{ n int }
	type Action struct{ n int }
	var g Getter = local{}
	_ = g
	fmt.Println(Int32{1}, Action{2})
}

type local struct{}

func (local) Get() int { return 0 }

func mk() Getter {
	type Int32 struct{ n int }
	return w[Int32]{}
}

type w[T any] struct{ v T }

func (w[T]) Get() int { return 3 }
