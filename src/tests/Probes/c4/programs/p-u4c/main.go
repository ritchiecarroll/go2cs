package main

import (
	"fmt"
	"u4c/api"
)

type item struct{ n int }

func (*item) Kind() string { return "item" }

type val struct{}

func (val) Kind() string { return "val" }

type listFunc[T api.Object] func() (T, error)

func checkNamed[T api.Object](list listFunc[T]) string { v, _ := list(); return v.Kind() }
func get() (*item, error)                               { return &item{}, nil }

func main() {
	fmt.Println(checkNamed(listFunc[*item](func() (*item, error) { return &item{}, nil })))
	fmt.Println(checkNamed(func() (val, error) { return val{}, nil }), checkNamed(get))
	fmt.Println(api.Check(func() (*item, error) { return &item{}, nil }), api.Check[val](func() (val, error) { return val{}, nil }))
}
