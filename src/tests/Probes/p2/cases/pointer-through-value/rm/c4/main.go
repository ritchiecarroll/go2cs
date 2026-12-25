package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](err error) (string, bool) {
	e, ok := errors.AsType[E](err)
	if !ok {
		return "", false
	}
	return e.Error(), true
}

func main() {
	fmt.Println(outer[*plain](&plain{"a"}))
}
