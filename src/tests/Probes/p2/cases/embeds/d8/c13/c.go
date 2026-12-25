// Package c13 is one shape.
package c13

import (
	"example.com/probe/lib"
	"fmt"
	"io"
	"strings"
)

type Doc struct{ lib.Reader }
type PDoc struct {
	*lib.Reader
	Name string
}
type Deep struct{ Doc }

func Run() string {
	d := Doc{lib.Reader{strings.NewReader("abcdef"), 1}}
	p := PDoc{&d.Reader, "p"}
	b := make([]byte, 1)
	n, _ := d.Read(b)
	m, _ := p.Read(b)
	var r io.Reader = d
	var q io.Reader = &p
	r.Read(b)
	q.Read(b)
	rd := d.Read
	rd(b)
	k, _ := Deep{d}.Read(b)
	_, ok := any(d).(io.Reader)
	_, okP := any(p).(io.Reader)
	return fmt.Sprint(n, m, k, string(b), ok, okP)
}
