package main

import "fmt"

type Action struct {
	Name string
	Run  func() error
}

func main() {
	acts := []Action{{"a", func() error { return nil }}}
	for _, a := range acts {
		fmt.Println(a.Name, a.Run())
	}
	var cb func(string)
	cb = func(s string) { fmt.Println(s) }
	cb("cb")
	defer func() { fmt.Println("d") }()
	go func() {}()
}
