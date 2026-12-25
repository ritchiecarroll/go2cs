package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func wrap[E error](e E) error { return fmt.Errorf("w %s: %w", e.Error(), e) }

func main() {
	var p *plain
	e := wrap(&plain{"a"})
	fmt.Println(e, errors.As(e, &p), p.s)
}
