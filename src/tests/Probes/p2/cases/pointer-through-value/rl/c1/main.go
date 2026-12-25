package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type box[E error] struct{ e E }

func (b box[E]) text() string { return b.e.Error() }

func main() {
	fmt.Println(box[*plain]{&plain{"a"}}.text())
}
