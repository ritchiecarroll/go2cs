package main

import (
	"errors"
	"fmt"
)

type CodeErr[T any] struct {
	Code T
}

func (e CodeErr[T]) Error() string { return fmt.Sprintf("code %v", e.Code) }

type PtrErr[T any] struct{ V T }

func (e *PtrErr[T]) Error() string { return fmt.Sprint("ptr ", e.V) }

func Fail[T any](v T) error { return CodeErr[T]{v} }

func main() {
	err := fmt.Errorf("wrap: %w", Fail(42))
	var ce CodeErr[int]
	fmt.Println(errors.As(err, &ce), ce.Code)
	var cs CodeErr[string]
	fmt.Println(errors.As(err, &cs))
	fmt.Println(errors.Is(err, CodeErr[int]{42}), errors.Is(err, CodeErr[int]{41}))
	var pe *PtrErr[float64]
	e2 := fmt.Errorf("x: %w", &PtrErr[float64]{2.5})
	fmt.Println(errors.As(e2, &pe), pe.V, err)
	var nilp *PtrErr[int]
	var e3 error = nilp
	fmt.Println(e3 == nil, nilp == nil)
}
