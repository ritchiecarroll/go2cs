package lib

import "fmt"

type Namer interface{ Who() string }
type Alias = Namer
type Gen[T any] interface{ Get() T }
type Num int

func (n Num) Who() string { return fmt.Sprint("num ", int(n)) }
func (n Num) Get() int    { return int(n) }

type Has struct {
	Namer
	N int
}
type HasAlias struct{ Alias }
type HasGen[T any] struct {
	Gen[T]
	Namer Namer
}
type String interface{ String() string }
type HasBoth struct {
	*Has
	error
}
type Sealed interface{ sealed() string }
type Impl struct{ S string }

func (i Impl) sealed() string { return "sealed " + i.S }

type HasSealed struct {
	Sealed
	Extra Namer
}

func Open(s Sealed) string { return s.sealed() }
func Mk(e error) HasBoth   { return HasBoth{&Has{Num(1), 2}, e} }
