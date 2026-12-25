package main

import "fmt"

func main() {
	m := map[string][2]int{"a": {1, 2}}
	if v, ok := m["a"]; ok {
		v[0] = 9
	}
	fmt.Println(m)
}
