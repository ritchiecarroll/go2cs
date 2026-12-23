package lib

type Base struct {
	id   int
	Name string
}
type Def Base
type Def2 Def

func NewDef(s string) Def { return Def{id: 2, Name: s} }
func ID(d Def) int        { return d.id }

type Inner struct {
	Kind int
	note string
}
type Wrap struct{ Inner }
type MD Wrap

func (m MD) Kinds() int   { return m.Inner.Kind }
func (m MD) Kind() string { return "MD" }

func NewMD(n int) MD { return MD{Inner{n, "n"}} }

type PWrap struct{ *Inner }
type PMD PWrap

func (m *PMD) Kind() string { return "PMD" }

func NewPMD(n int) PMD { return PMD{&Inner{n, "p"}} }

type Own struct{ Inner }

func (o Own) Kind() string { return "Own" }

type GInner[T any] struct {
	Kind T
	note string
}
type Box[T any] struct {
	id  int
	Val T
	GInner[T]
}
type DB[T any] Box[T]

func (d DB[T]) Kind() string { return "DB" }

func NewDB[T any](v T) DB[T]  { return DB[T]{id: 1, Val: v, GInner: GInner[T]{Kind: v}} }
func IDOf[T any](d DB[T]) int { return d.id }

type DI DB[int]

func NewDI(n int) DI { return DI(NewDB(n)) }
