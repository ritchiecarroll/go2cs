package main

import "fmt"

var registry = map[string]int{}

var _ = register("a", 1)

func register(n string, v int) bool { fmt.Println("register", n); registry[n] = v; return true }

func main() {
	fmt.Println("main start")
	fmt.Println(len(registry))
}
