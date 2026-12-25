package main

import "fmt"

type item struct{ n int }

func (i *item) Set(n int) { i.n = n }

func build[T any, P interface {
	*T
	Set(int)
}](n int) T {
	var t T
	P(&t).Set(n)
	return t
}

func main() { fmt.Println(build[item](4).n) }
