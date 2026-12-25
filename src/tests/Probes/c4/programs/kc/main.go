package main

import "fmt"

type key string

func main() {
	m := map[string]map[any]any{"a": {}}
	m["a"]["k"] = "v"
	m["a"][5] = "w"
	m["a"][key("z")] = 1
	fmt.Printf("%T %v\n", m, len(m["a"]))
	for k, v := range m["a"] {
		if k == "k" {
			fmt.Printf("%T %T\n", k, v)
		}
	}
}
