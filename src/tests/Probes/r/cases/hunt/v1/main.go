package main

import (
	"fmt"

	"wfB/lim"
)

type Local struct{ n string }

func (l *Local) Name() string { return "local " + l.n }

func Create(n string) *Local { return &Local{n} }

func main() { fmt.Println(lim.Wrap(Create)("x").Name()) }
