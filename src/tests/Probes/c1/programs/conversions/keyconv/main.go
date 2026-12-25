package main

import (
	"fmt"

	"example.com/keyconv/uv"
)

type Key struct {
	Text string
	Code rune
}

func (k Key) String() string { return uv.Key(k).String() }

type KeyPressMsg Key

func (k KeyPressMsg) Key() Key { return Key(k) }

func (k KeyPressMsg) Keystroke() string { return uv.Key(k).String() + "!" }

func main() {
	k := KeyPressMsg(uv.KeyPressEvent{Text: "a", Code: 'a'})
	fmt.Println(k.Key().String(), k.Keystroke(), k.Code)
}
