package main

import (
	"fmt"
	"runtime"
)

func line() int { _, _, l, _ := runtime.Caller(1); return l }

func entry(name string, v ...int) string {
	_, _, l, _ := runtime.Caller(1)
	return fmt.Sprint(name, l)
}

func table(name string, f func(), es ...string) { fmt.Println(name, es) }

func main() {
	table("t", func() {
		fmt.Println("x")
	}, entry("one", 1),
		entry("two", 2))
	fmt.Println(line(),
		line(),
		line())
	a := []int{
		line(),
		line(),
	}
	fmt.Println(a)
}
