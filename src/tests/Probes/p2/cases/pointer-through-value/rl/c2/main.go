package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func all[E error](es []E) (s string) {
	for _, e := range es {
		s += e.Error()
	}
	return
}

func main() {
	fmt.Println(all([]*plain{{"a"}, {"b"}}))
}
