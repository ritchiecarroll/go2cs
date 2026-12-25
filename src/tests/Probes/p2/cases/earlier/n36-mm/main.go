package main

import "fmt"

func Main() string { return "Main" }

func apply(f func() string) string { return f() }

func main() {
	fmt.Println(Main())
	fmt.Println(apply(Main))
	f := Main
	fmt.Println(f())
}
