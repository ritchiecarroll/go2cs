package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }
type item struct{ n int }

func (i *item) Less(j *item) bool { return i.n < j.n }

func mk[T Lesser[T]](a, b T) []T { if b.Less(a) { return []T{b, a} }; return []T{a, b} }

func main() { r := mk(&item{2}, &item{1}); fmt.Println(r[0].n) }
