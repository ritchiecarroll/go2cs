package main

import (
	"fmt"

	"example.com/a1/uv"
)

type Key struct {
	Text string
	Code rune
}

func (k Key) String() string { return uv.Key(k).String() }

type PressMsg Key

func (p PressMsg) Key() Key { return Key(p) }
func (p PressMsg) U() string { return uv.Key(p).String() }

func main() {
	k := Key{"a", 'a'}
	fmt.Println(k, PressMsg(k).Key(), PressMsg(k).U())
}
