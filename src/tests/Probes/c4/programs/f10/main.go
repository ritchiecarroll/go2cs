package main

import (
	"bytes"
	"fmt"

	"example.com/f10/lib"
)

type Alias = lib.ReadWriter
type T1 struct{ lib.Other }

func (T1) Write(p []byte) (int, error) { return 42, nil }

type T struct {
	Alias
	T1
}
type reader interface{ Read([]byte) (int, error) }

func main() {
	b, d := bytes.NewBufferString("near.again"), bytes.NewBufferString("deep.wrong")
	p := make([]byte, 5)
	t := T{Alias: Alias{b}, T1: T1{lib.Other{d}}}
	n, _ := t.Read(p)
	m, _ := t.Write([]byte("x"))
	fmt.Println("call:", n, m, string(p))
	r, ok := any(t).(reader)
	fmt.Println("asserted:", ok)
	if ok {
		r.Read(p)
		fmt.Println("asserted reads:", string(p))
	}
}
