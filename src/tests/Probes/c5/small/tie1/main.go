package main

import "fmt"

type A struct{}

func (A) Decode() string { return "A" }

type B struct{}

func (B) Decode() string { return "B" }

type C struct{}

func (C) Decode() string { return "C" }

type Two struct {
	A
	B
}
type Over Two
type W struct{ C }
type T struct {
	Over
	W
}

func main() {
	_, ok := any(T{}).(interface{ Decode() string })
	fmt.Println(ok)
}
