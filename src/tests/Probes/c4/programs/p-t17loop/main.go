package main

import "fmt"

type T struct{ n int }

func ok(f func() int, m int) bool { return f() < m }

func main() {
	for t := (T{0}); ok(func() int { return t.n }, 30); t.n += 10 {
		fmt.Println(t.n)
	}
}
