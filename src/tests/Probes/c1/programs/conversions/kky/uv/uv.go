package uv

import "fmt"

type KeyMod int

type Key struct {
	Text string
	Mod  KeyMod
	Code rune
}

func (k Key) Keystroke() string { return fmt.Sprintf("uv %q %d %c", k.Text, k.Mod, k.Code) }

type Mouse struct{ X, Y int }

func (m Mouse) String() string { return fmt.Sprint("mouse ", m.X, m.Y) }
