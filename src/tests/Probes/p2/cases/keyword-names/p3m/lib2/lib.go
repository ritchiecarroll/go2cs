package lib2

import "fmt"

type Sealed interface {
	Name() string
	seal()
}

func Use(s Sealed) { fmt.Print(s.Name(), " "); s.seal(); fmt.Println() }

type Thing struct{ N string }

func (t Thing) Name() string { return t.N }
func (t Thing) seal()        { fmt.Print(t.N, " sealed") }

type HoldsSealed struct{ Sealed }
type Big interface {
	Sealed
	More() string
}

func (t Thing) More() string { return "more" }

type HoldsBig struct{ Big }
type NamedBig HoldsBig

// Empty has the marker itself, over an interface that has it too.
type Empty struct{ Sealed }

func (Empty) seal() {}

type Unimplemented struct{}

func (Unimplemented) seal() {}

type HoldsUn struct{ Unimplemented }

type Namer interface{ Name() string }
type HoldsNamer struct{ Namer }
type Sealer interface{ seal() }
type HoldsSealer struct{ Sealer }

type hidden struct{ Sealed }
type Hidden struct{ hidden }

func NewHidden(s Sealed) Hidden { return Hidden{hidden{s}} }

// Gen is generic over the interface it embeds.
type Asks[T any] interface {
	Name() string
	ask(T) (T, error)
}

func Ask[T any](a Asks[T], v T) string {
	r, err := a.ask(v)
	return fmt.Sprint(a.Name(), " ", r, " ", err)
}

type Asker struct{ N string }

func (a Asker) Name() string           { return a.N }
func (a Asker) ask(v int) (int, error) { return v * 2, fmt.Errorf("asked %d", v) }
func (a Asker) Extra(xs string) int    { return len(xs) }

type BigAsks[T any] interface {
	Asks[T]
	Extra(xs string) int
}
type HoldsBigAsks struct{ BigAsks[int] }
type NamedBigAsks HoldsBigAsks

// Both has the method from two interfaces it embeds.
type Both interface {
	Sealed
	Sealer
}
type HoldsBoth struct{ Both }
type NamedBoth HoldsBoth
