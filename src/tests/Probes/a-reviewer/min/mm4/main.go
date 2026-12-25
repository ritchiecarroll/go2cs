package main

import "fmt"

func main() {
	m := map[string]map[string][]int{"a": {"b": {1, 2}}}
	m["a"]["b"][1] += 5
	m["a"]["b"][0]++
	n := map[string]map[string]string{"a": {}}
	n["a"]["b"] += "x"
	fmt.Println(m, n)
}
