package main

import "fmt"

var W = q
var V = q(3)
var B = box[int]{}.get()

type box[T any] struct{ v T }

func (b box[T]) get() int { return other }

func p(n int) int {
	if n == 0 {
		return base
	}
	return q(n - 1)
}
func q(n int) int { return p(n) + 1 }

func main() { fmt.Println(V, W(1), B) }
