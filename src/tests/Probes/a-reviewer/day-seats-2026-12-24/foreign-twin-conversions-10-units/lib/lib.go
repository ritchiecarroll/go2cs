// Types whose names another package has too.
package lib

type Key struct {
	Code int
	Text string
}

func (k Key) Who() string { return "lib.Key" }

type Mouse struct{ X, Y int }

func (m Mouse) Who() string { return "lib.Mouse" }

type Wheel Mouse

func (w Wheel) Who() string { return "lib.Wheel" }

type Click Wheel

type Num int

func (n Num) Who() string { return "lib.Num" }

type Name string
type File struct{ Path string }
type Pair[A, B any] struct {
	First  A
	Second B
}
