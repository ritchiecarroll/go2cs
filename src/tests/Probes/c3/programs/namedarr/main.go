package main

import "fmt"

type box[A any] struct{ C A }

func ask[A any](a any) bool { _, ok := a.(*box[A]); return ok }
func mk[A any](v A) any     { return &box[A]{v} }

func askVal[A any](a any) bool { _, ok := a.(box[A]); return ok }
func mkVal[A any](v A) any     { return box[A]{v} }

func askSame[A any](a any) bool { _, ok := a.(*struct{ S A }); return ok || a == nil }

func both[A, B any](v A) bool {
	mk := func() any { return &struct{ S A }{v} }
	_, ok := mk().(*struct{ S B })
	return ok
}

func main() {
	fmt.Println("named", ask[[2]int](mk([2]int{})), ask[[3]int](mk([2]int{})))
	fmt.Println("named value", askVal[[2]int](mkVal([2]int{})), askVal[[3]int](mkVal([2]int{})))
	fmt.Println("one function", both[[2]int, [2]int]([2]int{}), both[[2]int, [3]int]([2]int{}))
	_, ok := mk([2]int{}).(*box[[3]int])
	fmt.Println("concrete", ok)
}
