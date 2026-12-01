package main

import "fmt"

type SB interface {
	~string | ~[]byte
	comparable
}

func firstB[T SB](t T) byte { return t[0] }

func same[T SB](a, b T) bool { return a == b }

func main() {
	fmt.Println(firstB("go"), same("a", "a"))
}
