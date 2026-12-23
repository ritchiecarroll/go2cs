package main

import (
	"fmt"
	"io"
	"io/fs"

	"ForeignValueTypeConstraint/lib/hand"
	"ForeignValueTypeConstraint/lib/named"
)

type memory struct{ text string }

func (m *memory) Read(b []byte) (int, error) { return copy(b, m.text), io.EOF }

func (m *memory) Close() error { return nil }

func (m *memory) Stat() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

// based passes interfaces, and type parameters under them, that lead to the callee's interface in C#: each call keeps the
// source's spelling. later is declared below its use.
func based() {
	var f fs.File = &memory{"file"}
	var l later = &memory{"later"}
	var c io.ReadCloser = &memory{"closer"}
	fmt.Println(named.Read(f), named.Read(l), named.Read(c))
	fmt.Println(hand.Renamed(small(1)), hand.Renamed(fmt.Stringer(small(2))), hand.Nested(small(3)))
	fmt.Println(hand.Big(small(4)), hand.Big(text(small(5))))
	n := hand.BigAs(small(6))
	fmt.Println(n, n == named.Namer(small(6)), hand.BigAs(text(nil)) == nil)
}

type later interface {
	Read([]byte) (int, error)
	Close() error
}
