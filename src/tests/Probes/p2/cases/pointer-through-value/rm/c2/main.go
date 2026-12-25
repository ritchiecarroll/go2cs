package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type box[E error] struct{ e E }

func peek[E error](b *box[E]) bool { return b != nil }

func main() {
	fmt.Println(peek(&box[*plain]{}))
}
