package main

import "fmt"

type T struct{ n int }

func (t T) Sum(a int) int { return t.n + a }

func main() {
	f := interface{ Sum(int) int }.Sum
	fmt.Println(f(T{1}, 2))
	g := struct{ T }.Sum
	fmt.Println(g(struct{ T }{T{3}}, 4))
	h := (*struct{ T }).Sum
	fmt.Println(h(&struct{ T }{T{5}}, 6))
}
