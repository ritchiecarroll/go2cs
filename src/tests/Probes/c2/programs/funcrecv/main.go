package main

import "fmt"

type hook func(int) int

func (*hook) Name() string { return "hook" }

func (h hook) IsNil() bool { return h == nil }

type named interface{ Name() string }

type nilly interface{ IsNil() bool }

func main() {
	h := hook(func(n int) int { return n + 1 })
	var n named = &h
	var empty hook
	var e nilly = empty
	fmt.Println(n.Name(), h(1), e.IsNil(), nilly(h).IsNil())
}
