package main

import "fmt"

type T struct{ n int }

func (t T) V(xs ...int) string           { return fmt.Sprint(t.n, xs) }
func (t T) W(s string, xs ...any) string { return fmt.Sprint(t.n, s, len(xs)) }
func (t *T) P(xs ...int) int             { t.n += len(xs); return t.n }

func use(f func(...int) string) string { return f(7, 8, 9) }

type S struct{ f func(...int) string }

func give(t T) func(...int) string { return t.V }

func main() {
	t := T{1}
	f := t.V
	fmt.Println(f(1, 2), f(), f([]int{3}...))
	var g func(...int) string = t.V
	t.n = 5
	fmt.Println(g(1), use(t.V), S{t.V}.f(4), give(t)(5, 6))
	w := t.W
	fmt.Println(w("a", 1, "b"), w("c"))
	p := t.P
	fmt.Println(p(1, 2), t.n)
	g = t.V
	fmt.Println(g(1, 1))
	m := map[string]func(...int) string{"v": t.V}
	fmt.Println(m["v"](2))
	fs := []func(...int) string{t.V, T{9}.V}
	fmt.Println(fs[0](), fs[1](1))
}
