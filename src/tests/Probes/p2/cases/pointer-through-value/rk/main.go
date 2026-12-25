package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func as[E error](err error) (E, bool) {
	var e E
	ok := errors.As(err, &e)
	return e, ok
}

func is[E error](err error) bool {
	_, ok := err.(E)
	return ok
}

func must[E error](err error) E {
	var e E
	if errors.As(err, &e) {
		return e
	}
	panic("no")
}

type box[E error] struct{ e E }

func (b box[E]) String() string { return b.e.Error() }

func main() {
	err := fmt.Errorf("w: %w", &plain{"a"})
	p, ok := as[*plain](err)
	fmt.Println(p, ok, is[*plain](&plain{}), is[*fs.PathError](&plain{}))
	_, e2 := os.Open("/none")
	q, ok := as[*fs.PathError](e2)
	fmt.Println(q.Op, ok, must[*fs.PathError](e2).Path)
	fmt.Println(box[error]{err})
}
