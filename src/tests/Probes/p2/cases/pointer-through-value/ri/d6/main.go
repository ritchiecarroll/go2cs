package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct {
	lib.I
	*log
}
type log struct{ s string }

func (l *log) Set(s string) { l.s = s }

func main() {
	o := &own{lib.New("a"), &log{}}
	fmt.Println(lib.Set(o, "b"), o.s)
}
