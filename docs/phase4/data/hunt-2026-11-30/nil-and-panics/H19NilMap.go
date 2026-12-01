package main

import "fmt"

func main() {
	var m map[string]int
	fmt.Println(m == nil, len(m), m["x"])
	v, ok := m["x"]
	fmt.Println(v, ok)
	for k := range m {
		fmt.Println(k)
	}
	delete(m, "x")
	fmt.Printf("%v %#v %T\n", m, m, m)
	defer func() { fmt.Println("recovered:", recover()) }()
	m["x"] = 1
	fmt.Println("unreached")
}
