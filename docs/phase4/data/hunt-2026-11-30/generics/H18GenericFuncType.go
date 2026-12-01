package main

import (
	"errors"
	"fmt"
)

type Handler[T any] func(T) error

func (h Handler[T]) Then(next Handler[T]) Handler[T] {
	return func(v T) error {
		if err := h(v); err != nil {
			return err
		}
		return next(v)
	}
}

type Pred[T any] func(T) bool

func (p Pred[T]) Not() Pred[T] { return func(v T) bool { return !p(v) } }

func main() {
	var log []string
	h := Handler[int](func(i int) error { log = append(log, fmt.Sprint("a", i)); return nil })
	h2 := h.Then(func(i int) error {
		if i > 1 {
			return errors.New("too big")
		}
		log = append(log, fmt.Sprint("b", i))
		return nil
	})
	fmt.Println(h2(1), h2(2), log)
	even := Pred[int](func(i int) bool { return i%2 == 0 })
	fmt.Println(even(2), even.Not()(2), even.Not().Not()(3))
	var nh Handler[string]
	fmt.Println(nh == nil)
}
