package main

import (
	"fmt"
)

type obj interface{ Kind() string }
type item struct{}

func (*item) Kind() string { return "item" }

type listFunc[T obj] func() (T, error)

func checkNamed[T obj](list listFunc[T]) string { v, _ := list(); return v.Kind() }
func main() {
	fmt.Println(checkNamed(func() (*item, error) { return &item{}, nil }))
	fmt.Println(checkNamed[*item](func() (*item, error) { return &item{}, nil }))
	fmt.Println(checkNamed(listFunc[*item](func() (*item, error) { return &item{}, nil })))
}
