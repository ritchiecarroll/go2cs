package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type byValue struct{ s string }

func (p byValue) Error() string { return p.s }

type failed struct{ error }

func text[E error](err E) string { return err.Error() }

func join[E error](errs ...E) (s string) {
	for _, e := range errs {
		s += e.Error()
	}
	return
}

func isNil[E error](e E) bool { return any(e) == nil }

func main() {
	fmt.Println(text(&plain{"a"}))
	fmt.Println(text(&byValue{"b"}), text(byValue{"c"}))
	fmt.Println(join(&plain{"a"}, &plain{"b"}), isNil(&plain{}))
	_, err := os.Open("/none")
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println(e.Op, text(e))
	}
	fmt.Println(text(&failed{errors.New("f")}))
}
