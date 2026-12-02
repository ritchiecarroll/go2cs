package main

import "fmt"

type shower interface {
	Show() string
	Rank() int
}

type I int

func (i I) Show() string { return fmt.Sprint("I", int(i)) }
func (i I) Rank() int    { return int(i) }

func same[T shower](v T) T {
	var w T = v
	return w
}

func pass[T shower](v T) string { return inner(v) }

func inner[T shower](v T) string { return v.Show() }

func list[T shower](v T) []T { return append([]T{}, v) }

type box[T shower] struct{ v T }

func mk[T shower](v T) box[T] { return box[T]{v: v} }

func asShower[T shower](v T) shower { return v }

func main() {
	fmt.Println(same(I(1)).Show(), pass(I(2)), list(I(3))[0].Rank(), mk(I(4)).v.Show(), asShower(I(5)).Show())
}
