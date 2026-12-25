package main

import (
	"bytes"
	"fmt"
)

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }
func (s small) Extra() int     { return int(s) * 2 }

type big interface {
	String() string
	Extra() int
}

type sink interface {
	Write(p []byte) (int, error)
	Len() int
}

type rw interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Len() int
}

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

type pair struct{ a, b int }

func (p pair) String() string { return fmt.Sprint("pair", p.a, p.b) }

type opt struct{ set bool }

func (o *opt) String() string { return fmt.Sprint("opt", o != nil && o.set) }

type myStr fmt.Stringer

type embMy interface{ myStr }

func main() { calls(); kinds() }
