// Promoted fields and an embedded interface through embeds that have their type's name.
package main

import (
	"fmt"

	"P54B/in"
	"P54B/mid"
)

type Inline struct{ mid.Header }

type Deep struct{ *Inline }

type Wrap struct{ mid.Reader }

type Reader struct{ mid.Reader }

type PB struct{ mid.Base }

type Header struct{ mid.Header }

func fields() {
	var i Inline
	i.N = 3
	i.KV = append(i.KV, "a")
	p := &i.N
	*p++
	pi := &i
	pi.N += 2
	pi.KV = append(pi.KV, "b")
	fmt.Println(1, i.N, i.KV, pi.KV[1], len(i.KV), i.Header.Header.N)

	d := Deep{&Inline{}}
	d.N = 1
	d.KV = []string{"d"}
	q := &d.KV
	*q = append(*q, "e")
	d.N++
	pd := &d
	pd.N *= 5
	fmt.Println(2, d.N, d.KV, pd.KV[0], *q)

	pb := PB{mid.Base{Header: &in.Header{}}}
	pb.N = 4
	pb.KV = append(pb.KV, "x")
	pb.Set("y")
	ppb := &pb
	ppb.N++
	n := &ppb.N
	*n += 10
	fmt.Println(3, pb.N, pb.KV, ppb.KV)

	var h Header
	h.N = 7
	h.KV = append(h.KV, "h")
	ph := &h
	ph.N++
	hn := &ph.N
	*hn *= 2
	h.Set("s")
	fmt.Println(4, h.N, h.KV, ph.Header.Header.KV, h.Header.N)
}

func ifaces() {
	w := Wrap{mid.Reader{Reader: in.R{S: "w"}}}
	r := &Reader{mid.Reader{Reader: in.R{S: "r"}}}
	var rd in.Reader = w
	f := w.Read
	g := r.Read
	fmt.Println(5, w.Read(), r.Read(), rd.Read(), f(), g())
	rd = r
	defer fmt.Println(7, r.Read())
	fmt.Println(6, rd.Read(), w.Reader.Read(), r.Reader.Reader.Read(), (*Reader).Read(r), Wrap.Read(w))
}

func main() {
	fields()
	ifaces()
}
