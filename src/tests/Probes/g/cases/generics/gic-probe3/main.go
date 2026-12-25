package main

import "fmt"

func Echo[T any](t T) T { return t }

func Pair[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

func main() {
	fmt.Println(Echo("hello"), len(Echo("world")))
	m := Pair("key", 1)
	fmt.Println(m["key"])
}
