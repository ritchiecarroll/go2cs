package main

import (
	"fmt"
	"lf1/dirty"
)

func main() {
	var m dirty.Map[string, dirty.CloneableMap[string, string]]
	m.Set("a", dirty.CloneableMap[string, string]{"x": "y"})
	fmt.Println(m.Get("a"))
}
