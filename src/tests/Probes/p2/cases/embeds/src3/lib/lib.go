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
