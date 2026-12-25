package main

import "fmt"

type S struct{ A [2]int }

func show(tag string, a [2]int, s S) { fmt.Println(tag, a, s) }

func main() {
	a := [2]int{1, 2}
	s := S{[2]int{1, 2}}
	defer show("defer", a, s)
	defer fmt.Println("defer-println", a, s)
	done := make(chan bool)
	go func(x [2]int, y S) {
		fmt.Println("go", x, y)
		done <- true
	}(a, s)
	<-done
	a[0] = 9
	s.A[0] = 9
	fmt.Println("main", a, s)
}
