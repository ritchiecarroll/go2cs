package main

import "fmt"

type T struct{ v int }

func (t *T) Str() string {
	if t == nil {
		return "nil"
	}
	t.v++
	return fmt.Sprint(t.v)
}

func viaParam(p *T) string { return (*p).Str() }

func main() {
	t := &T{}
	fmt.Println((*t).Str(), viaParam(t))
	x := T{}
	px := &x
	fmt.Println((*px).Str(), x.Str(), x.v)
}
