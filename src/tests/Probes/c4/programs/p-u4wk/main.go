package main

import (
	"fmt"
	"u4wk/api"
)

type item struct{}

func (*item) Kind() string { return "item" }

func check[T api.Object](list func() (T, error)) string { v, _ := list(); return v.Kind() }

func main() { fmt.Println(check(func() (*item, error) { return &item{}, nil })) }
