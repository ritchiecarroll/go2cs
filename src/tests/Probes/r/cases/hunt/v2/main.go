package main

import (
	"context"
	"errors"
	"fmt"

	"wfK/lim"
)

type Local struct{ n string }

func (l *Local) Name() string { return "local " + l.n }

func Create(_ context.Context, n string, log func(string, ...any)) (*Local, error) {
	if n == "" {
		return nil, errors.New("no name")
	}
	log("made %s", n)
	return &Local{n}, nil
}

func main() {
	f := lim.Wrap(Create)
	fmt.Println(f(context.Background(), ""))
	b, err := f(context.Background(), "x")
	fmt.Println(b.Name(), err)
}
