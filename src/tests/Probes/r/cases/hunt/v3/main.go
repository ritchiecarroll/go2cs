package main

import (
	"errors"
	"fmt"

	"wfA/lim"
)

type Local struct{ n string }

func (l *Local) Name() string { return "local " + l.n }

func Create(n string) (*Local, error) {
	if n == "" {
		return nil, errors.New("no name")
	}
	return &Local{n}, nil
}

func main() {
	f := lim.Wrap(Create)
	fmt.Println(f(""))
	b, err := f("x")
	fmt.Println(b.Name(), err)
}
