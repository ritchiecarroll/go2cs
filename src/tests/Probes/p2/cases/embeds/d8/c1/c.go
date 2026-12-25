// Package c1 is one shape.
package c1

import (
	"fmt"
	"io"
	"strings"
)

type Reader struct {
	io.Reader
	N int
}
type Doc struct{ Reader }

func Run() string {
	d := Doc{Reader{strings.NewReader("abcdef"), 1}}
	b := make([]byte, 2)
	n, err := d.Read(b)
	var r io.Reader = d
	m, _ := r.Read(b)
	var v any = d
	q, ok := v.(io.Reader)
	k := 0
	if ok {
		k, _ = q.Read(b)
	}
	f := d.Read
	z, e := f(b)
	return fmt.Sprint(n, err, m, ok, k, string(b), z, e, d.N)
}
