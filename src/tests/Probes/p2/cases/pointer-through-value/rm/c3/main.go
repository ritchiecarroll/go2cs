package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](err error) (E, bool) { return errors.AsType[E](err) }

func main() {
	p, ok := outer[*plain](&plain{"a"})
	fmt.Println(p.s, ok)
}
