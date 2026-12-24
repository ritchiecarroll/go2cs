package uv

import "fmt"

type Key struct {
	Text string
	Code rune
}

func (k Key) Keystroke() string { return fmt.Sprintf("uv %q %c", k.Text, k.Code) }

type Mouse struct{ X, Y int }

func (m Mouse) Where() string { return fmt.Sprint("uv.Mouse ", m.X, m.Y) }

type Wheel Mouse

func (m Wheel) Where() string { return fmt.Sprint("uv.Wheel ", m.X, m.Y) }

type Mod float64

type Pair[T any] struct{ A, B T }

func (p Pair[T]) Sum() string { return fmt.Sprint("uv.Pair ", p.A, p.B) }
