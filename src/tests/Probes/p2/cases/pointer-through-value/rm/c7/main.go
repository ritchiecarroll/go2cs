package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](err error) string {
	var e E
	if errors.As(err, &e) {
		return e.Error()
	}
	return "no"
}

func main() {
	fmt.Println(outer[*plain](&plain{"a"}), outer[*plain](errors.New("x")))
}
