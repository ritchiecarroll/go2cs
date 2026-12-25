package main

import (
	"fmt"

	"kky/uv"
)

type KeyMod = uv.KeyMod

type Key struct {
	Text string
	Mod  KeyMod
	Code rune
}

func (k Key) String() string    { return "own " + k.Text }
func (k Key) Keystroke() string { return uv.Key(k).Keystroke() }

type KeyPressMsg Key

func (k KeyPressMsg) String() string    { return Key(k).String() }
func (k KeyPressMsg) Keystroke() string { return uv.Key(k).Keystroke() }
func (k KeyPressMsg) Key() Key          { return Key(k) }

type KeyReleaseMsg Key

func (k KeyReleaseMsg) Keystroke() string { return uv.Key(k).Keystroke() }

type Mouse struct{ X, Y int }

type MouseMsg Mouse

func translate(ev any) any {
	switch e := ev.(type) {
	case uv.Key:
		return KeyPressMsg(e)
	case uv.Mouse:
		return MouseMsg(e)
	}
	return nil
}

func main() {
	k := Key{"a", 2, 'x'}
	fmt.Println(k, k.Keystroke())
	p := KeyPressMsg(k)
	fmt.Println(p, p.Keystroke(), p.Key())
	fmt.Println(KeyReleaseMsg(k).Keystroke())
	fmt.Printf("%T %+v\n", translate(uv.Key{Text: "b", Code: 'y'}), translate(uv.Key{Text: "b", Code: 'y'}))
	fmt.Printf("%T %+v\n", translate(uv.Mouse{X: 1, Y: 2}), translate(uv.Mouse{X: 1, Y: 2}))
	u := uv.Key(k)
	back := Key(u)
	fmt.Println(u, back == k, uv.Mouse(Mouse{3, 4}))
}
