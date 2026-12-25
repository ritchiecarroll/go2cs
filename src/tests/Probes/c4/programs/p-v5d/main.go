package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }
type item struct{ n int }

func (i *item) Less(j *item) bool { return i.n < j.n }

func mn[T Lesser[T]](f func() T, b T) T { a := f(); if b.Less(a) { return b }; return a }

func main() { fmt.Println(mn(func() *item { return &item{2} }, &item{1}).n) }
