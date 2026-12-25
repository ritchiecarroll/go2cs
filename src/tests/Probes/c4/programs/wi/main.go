package main

import (
	"fmt"
	"io"
	"strings"
)

type X struct {
	io.Reader
	K int
}
type D X
type Al = X
type A struct{ X }
type B struct {
	*Al
	A
	N int
}
type C struct {
	D
	A
	N int
}

func main() {
	b := B{&X{strings.NewReader("alias"), 1}, A{X{strings.NewReader("name"), 2}}, 3}
	c := C{D{strings.NewReader("defined"), 1}, A{X{strings.NewReader("name"), 2}}, 3}
	for _, r := range []io.Reader{b, c} {
		s, err := io.ReadAll(r)
		fmt.Println(string(s), err)
	}
}
