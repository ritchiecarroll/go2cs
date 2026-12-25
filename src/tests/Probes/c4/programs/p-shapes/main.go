package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
)

type node interface{ kind() string }
type clause struct{ n int }

func (*clause) kind() string { return "clause" }

type spec struct{ n int }

func (*spec) kind() string { return "spec" }

type link struct {
	Text []int
	URL  string
}

func (*link) kind() string { return "link" }

type par struct {
	pos  int
	tok  string
	next *par
}

func (p *par) parseCaseClause() *clause { p.pos++; return &clause{p.pos} }
func (p *par) parseSpec(tok string, f func(int) int) *spec {
	p.pos = f(p.pos)
	return &spec{p.pos}
}
func (p *par) at(i int) *clause { return &clause{i + p.pos} }

type toR struct{ v int }

func (toR) kind() string { return "toR" }
func toRType(i int) node { return toR{i} }

type sock struct{ Addr [4]byte }
type uni struct{ OnLink uint8 }

func parseText(out []int, text string, b bool) []int { return append(out, len(text)) }

type dumpConn struct {
	io.Writer
	io.Reader
}

type reader struct{ c chan int }

func (r *reader) Read(b []byte) (int, error) { return 0, io.EOF }

func dial(req string) (string, error) {
	var buf bytes.Buffer
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	dr := &reader{c: make(chan int)}
	f := func(net, addr string) (io.ReadWriter, error) {
		return &dumpConn{io.MultiWriter(&buf, pw), dr}, nil
	}
	c, err := f("a", "b")
	_ = c
	return buf.String(), err
}

func main() {
	p := &par{}
	var list, in []node
	for i := 0; i < 2; i++ {
		list = append(list, p.parseCaseClause())
		in = append(in, toRType(i))
		list = append(list, p.parseSpec(p.tok, func(i int) int { return i + 1 }))
		list = append(list, p.at(i))
	}
	text, start, i := "abcdef", 1, 4
	list = append(list, &link{Text: parseText(nil, text[start+1:i], false), URL: text[:start]})
	sa, puni := &sock{[4]byte{1, 2, 3, 4}}, &uni{24}
	var ifat []net.Addr
	ifat = append(ifat, &net.IPNet{IP: net.IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3]), Mask: net.CIDRMask(int(puni.OnLink), 32)})
	ifat = append(ifat, &net.IPAddr{IP: net.IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])})
	fmt.Println(len(list), len(in), ifat)
	fmt.Println(dial("x"))
}
