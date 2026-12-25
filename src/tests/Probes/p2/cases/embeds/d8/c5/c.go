// Package c5 is one shape.
package c5

import (
	"fmt"
	"io"
	"strings"
)

type Reader struct {
	io.Reader
	N int
}
type Both struct {
	Reader
	io.Writer
}

func Run() string {
	var out strings.Builder
	d := Both{Reader{strings.NewReader("abcdef"), 1}, &out}
	n, err := io.Copy(d, d)
	var v any = d
	_, ok := v.(io.ReadWriter)
	return fmt.Sprint(n, err, ok, out.String())
}
