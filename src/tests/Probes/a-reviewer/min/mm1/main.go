package main

import "fmt"

func main() {
	m := map[string]map[string]int{"a": {"b": 1}}
	m["a"]["b"]++
	fmt.Println(m)
}
