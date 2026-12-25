package mid

import "em2/lib"

type Mid struct{ lib.V }
type low struct{ lib.V }
type Twice struct {
	low
	lib.V
}
type seals struct{}

func (seals) seal() string { return "mid seal" }

type Both struct {
	seals
	lib.Holder
}
type GTwice[T any] struct {
	Held T
	*lib.Counter
	lib.Text
}
type Over Twice

func NewTwice(s string) Twice { return Twice{low{lib.V{s + "low"}}, lib.V{s}} }
func NewBoth(s string) Both   { return Both{seals{}, lib.NewHolder(s)} }
