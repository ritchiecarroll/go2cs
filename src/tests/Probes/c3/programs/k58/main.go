package main

import "fmt"

type T struct{ n int }

func (t *T) Sum(a ...int) (s int) {
	for _, v := range a {
		s += v
	}
	return s + len(a)
}

func (t T) Join(sep string, a ...string) string { return fmt.Sprint(t.n, sep, a) }

func main() {
	fmt.Println((*T).Sum(nil, 1, 2), (*T).Sum(nil), (*T).Sum(&T{1}, 1), (*T).Sum(nil, []int{1, 2}...))
	fmt.Println(T.Join(T{1}, "-", "a", "b"), (*T).Join(&T{2}, "+"))
}
