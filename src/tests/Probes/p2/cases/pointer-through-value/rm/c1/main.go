package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type box[E error] struct{ e E }

func main() {
	b := box[*plain]{&plain{"a"}}
	fmt.Println(b.e.s)
}
