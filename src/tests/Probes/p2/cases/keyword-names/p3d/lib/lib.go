package lib

type Gate interface {
	Name() string
	lock() string
}
type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }

type Holds struct{ Gate }
type hidden struct{ Gate }
type Hidden struct{ hidden }
type Named Holds
type Deep struct{ Hidden }

func NewHidden(g Gate) Hidden { return Hidden{hidden{g}} }

type own struct{ N string }

func (o *own) Name() string { return o.N }
func (o *own) lock() string { return o.N + ".own" }

type Own struct{ own }
type OwnP struct{ *own }

func NewOwnP(n string) OwnP { return OwnP{&own{n}} }

func Use(g Gate) string { return g.Name() + " " + g.lock() }

type Tag struct{ X int }

type Asks[T any] interface {
	Name() string
	ask(v T) string
}
type Asker[T any] struct{ N string }

func (a Asker[T]) Name() string   { return a.N }
func (a Asker[T]) ask(v T) string { return a.N + ".ask" }

type HoldsAsks[T any] struct{ Asks[T] }

func Ask[T any](a Asks[T], v T) string { return a.Name() + " " + a.ask(v) }

type Door2 = Gate
type HoldsAlias struct{ Door2 }
