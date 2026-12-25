package main

import "fmt"

type Getter interface{ Get() int }

type Box[T any] struct{}

func (Box[T]) Get() int { return 1 }

func localType() int {
	type Int32 int32
	var g Getter = Box[Int32]{}
	return g.Get()
}

func main() {
	fmt.Println(localType())
}
