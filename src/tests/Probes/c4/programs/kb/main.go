package main

import "fmt"

func main() {
	m := map[string]map[any]int{"a": {}}
	m["a"]["k"+"l"] = 1
	m["a"][""] = 2
	fmt.Println(m)
}
