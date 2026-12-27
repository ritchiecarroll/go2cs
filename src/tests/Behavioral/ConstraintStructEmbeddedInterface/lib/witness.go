package lib

import "fmt"

type Logger interface {
	Namer
	Logf(f string, a ...any) string
	Move(dx, dy int, into *[]int) (n int, err error)
	Reset()
}

type Log struct{ N string }

func (i *Log) Name() string                   { return i.N }
func (i *Log) Logf(f string, a ...any) string { return i.N + fmt.Sprintf(f, a...) }
func (i *Log) Reset()                         { i.N = "reset" }
func (i *Log) Move(dx, dy int, into *[]int) (int, error) {
	*into = append(*into, dx, dy)
	return len(*into), fmt.Errorf("%s moved", i.N)
}

type Logged struct {
	Logger
	Extra int
}

type hidden interface{ Name() string }

// Hid embeds an interface that no other package can name.
type Hid struct {
	hidden
	K int
}

func NewHid(n hidden) Hid { return Hid{n, 1} }

type Low struct{ N int }

func (l Low) Name() string { return fmt.Sprint("low ", l.N) }

type Pair[A any] interface {
	Key() A
	Put(A) A
}
