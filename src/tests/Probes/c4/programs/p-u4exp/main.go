package main

import (
	"fmt"
	"u4exp/api"
)

type item struct{}

func (*item) Kind() string { return "item" }

type listFunc[T api.Object] func() (T, error)

func checkNamed[T api.Object](list listFunc[T]) string { v, _ := list(); return v.Kind() }

func main() { fmt.Println(checkNamed[*item](func() (*item, error) { return &item{}, nil })) }
