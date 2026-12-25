package main

import "fmt"

func main() {
	m := map[string]map[string]int{"a": {"b": 1}}
	m["a"]["b"] += 2
	fmt.Println(m)
}
