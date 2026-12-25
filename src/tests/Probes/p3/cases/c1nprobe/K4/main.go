package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

func (t Tagged[T, PT]) Size() int { return 1 }

func (t *Tagged[T, PT]) Ptr() PT { return &t.v }

func main() {
	tg := Tagged[Label, *Label]{v: Label{L: "k"}}

	// Method expressions and method values on the written instantiation.
	size := Tagged[Label, *Label].Size
	ptr := (*Tagged[Label, *Label]).Ptr
	bound := tg.Size
	ptr(&tg).Set("expr")
	fmt.Println(size(tg), bound(), tg.v)
}
