// Package c3 is one shape.
package c3

import (
	"fmt"
	"io"
	"strings"
)

type Reader struct {
	io.Reader
	N int
}
type PDoc struct {
	*Reader
	Name string
}

func Run() string {
	d := PDoc{&Reader{strings.NewReader("abcdef"), 1}, "p"}
	b := make([]byte, 2)
	n, err := d.Read(b)
	var r io.Reader = &d
	m, _ := r.Read(b)
	var v any = d
	q, ok := v.(io.Reader)
	k := 0
	if ok {
		k, _ = q.Read(b)
	}
	return fmt.Sprint(n, err, m, ok, k, string(b), d.N, d.Name)
}
