package main

import "fmt"

func main() {
	m := map[string]map[any]int{"a": {}}
	m["a"]["k"] = 1
	fmt.Println(m)
}
