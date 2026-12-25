package lib

type Inner[T any] struct {
	Kind T
	note string
}
type Box[T any] struct {
	id  int
	Val T
	Inner[T]
}
type DB[T any] Box[T]

func (d DB[T]) Kind() string { return "DB" }

func NewDB[T any](v T) DB[T] { return DB[T]{id: 1, Val: v, Inner: Inner[T]{Kind: v}} }
func ID[T any](d DB[T]) int  { return d.id }

type DI DB[int]

func NewDI(n int) DI { return DI(NewDB(n)) }
