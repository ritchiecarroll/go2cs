package main

import "fmt"

type counts map[string]int

func main() {
	m := map[string]counts{"a": {}}
	m["a"]["b"]++
	m["a"]["b"] += 2
	a := [2]map[string]int{{}, {}}
	a[1]["k"]++
	s := []map[string]int{{}}
	s[0]["k"] += 3
	fmt.Println(m, a, s)
}
