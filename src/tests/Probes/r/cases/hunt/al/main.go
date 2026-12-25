package main

import (
	"fmt"

	"al/ref"
)

// Adapter is an alias of another package's interface.
type Adapter = ref.TypeAdapter

type conv struct{ pre string }

func (c conv) NativeToValue(v any) string { return c.pre + fmt.Sprint(v) }

type baseList struct {
	Adapter
	size int
}

func (l *baseList) Size() int { return l.size }

type mutableList struct {
	*baseList
	more int
}

func (l *mutableList) Size() int { return l.size + l.more }

func use(v ref.Val) string { return fmt.Sprint(v.Size(), " ", v.NativeToValue(7)) }

func main() {
	b := &baseList{Adapter: conv{"b"}, size: 2}
	m := &mutableList{baseList: b, more: 3}
	fmt.Println(use(b), use(m))
	var a ref.TypeAdapter = m
	fmt.Println(a.NativeToValue(true))
}
