package main

import "fmt"

const ubig = 1<<63 + 1<<39 + 1

func named[T ~uint64 | ~float64]() T            { return ubig }
func lit[T ~uint64 | ~float64]() T              { return 1<<63 + 1<<39 + 1 }
func add[T ~uint64 | ~float64](x T) T           { return x + ubig }
func three[T ~uint64 | ~float32 | ~float64]() T { return ubig }

func main() {
	fmt.Println(named[uint64](), named[float64](), lit[uint64](), lit[float64]())
	fmt.Println(add[uint64](0), add[float64](0), three[uint64](), three[float32](), three[float64]())
}
