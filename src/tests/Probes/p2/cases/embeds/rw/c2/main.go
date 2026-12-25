package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func pick[E namer](e E) string {
	var z E
	if any(z) == nil {
		return "nil"
	}
	return e.Name()
}

func main() { fmt.Println(pick(&plain{"a"})) }
