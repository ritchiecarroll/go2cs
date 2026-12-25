package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func pick[E error](v error) string {
	e, ok := v.(E)
	if !ok {
		return "no"
	}
	return e.Error()
}

func in[E error](v error) string {
	switch e := v.(type) {
	case E:
		return "E " + e.Error()
	default:
		return "other"
	}
}

func main() {
	fmt.Println(pick[*plain](&plain{"a"}), pick[*plain](errors.New("x")))
	fmt.Println(in[*plain](&plain{"a"}), in[*plain](errors.New("x")))
}
