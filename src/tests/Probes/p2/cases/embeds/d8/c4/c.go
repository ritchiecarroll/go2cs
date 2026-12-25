// Package c4 is one shape.
package c4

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
type Deep struct{ Doc }
type Deeper struct{ *Deep }

func Run() string {
	d := Deep{Doc{Reader{strings.NewReader("abcdefgh"), 1}}}
	b := make([]byte, 2)
	n, err := d.Read(b)
	var r io.Reader = Deeper{&d}
	m, _ := r.Read(b)
	var v any = &d
	q, ok := v.(io.Reader)
	k := 0
	if ok {
		k, _ = q.Read(b)
	}
	fr := d.Read
	fr(b)
	return fmt.Sprint(n, err, m, ok, k, string(b), d.N)
}
