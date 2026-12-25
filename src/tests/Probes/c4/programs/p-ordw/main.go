package main

import "fmt"

type L struct{ a, b int }

func main() {
	l := L{1, 2}
	set := func() int { l.a = 9; return 1 }
	c := l
	fmt.Println(c, set())
}
