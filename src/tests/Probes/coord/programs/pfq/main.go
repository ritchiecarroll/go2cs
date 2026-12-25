package main

import (
	"fmt"
	"runtime/debug"
)

type F func(int) int

func (f *F) Ok() bool { return *f != nil }

func (f F) Call(a int) int { return a }

type both interface {
	Ok() bool
	Call(int) int
}

func main() {
	defer func() { r := recover(); fmt.Println(r); fmt.Println(string(debug.Stack())) }()
	var f F
	b := any(&f).(both)
	fmt.Println(b.Ok())
	fmt.Println(b.Call(2))
}
