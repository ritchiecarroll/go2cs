package main

import (
	"fmt"
	"io"
	"strings"

	"example.com/ownname/dns"
)

type Reader struct {
	io.Reader
	N int
}

type Doc struct{ Reader }

type PDoc struct {
	*Reader
	Name string
}

type Deep struct{ Doc }

type Both struct {
	Reader
	io.Writer
}

type Stringer struct{ fmt.Stringer }

type Label struct{ Stringer }

type text string

func (t text) String() string { return "text " + string(t) }

func main() {
	d := Doc{Reader{strings.NewReader("abcdef"), 1}}
	b := make([]byte, 2)
	n, err := d.Read(b)
	fmt.Println(n, err, string(b), d.N)
	var r io.Reader = d
	n, err = r.Read(b)
	fmt.Println(n, err, string(b))
	p := PDoc{&d.Reader, "p"}
	n, err = p.Read(b)
	fmt.Println(n, err, string(b), p.N)
	e := Deep{Doc{Reader{strings.NewReader("xyz"), 2}}}
	n, err = e.Read(b)
	fmt.Println(n, err, string(b))
	_, isReader := any(e).(io.Reader)
	w := &strings.Builder{}
	o := Both{Reader{strings.NewReader("copy"), 3}, w}
	m, err := io.Copy(o, o)
	fmt.Println(m, err, w, isReader)
	l := Label{Stringer{text("t")}}
	var s fmt.Stringer = l
	fmt.Println(l.String(), s, l)
	t := dns.New()
	e1, e2 := t.In()
	n, err = t.Read(b)
	fmt.Println(e1, e2, n, err, string(b), t.UDPSize)
}
