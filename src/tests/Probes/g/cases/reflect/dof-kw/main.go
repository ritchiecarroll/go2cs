package main

import "fmt"

type A struct{ B B }

type B struct {
	base   []A
	object map[string]A
}

type DB B

func main() {
	var d DB
	d.base = append(d.base, A{})
	p := &d.object
	*p = map[string]A{"k": {}}
	fmt.Println(len(d.base), len(d.object))
}
