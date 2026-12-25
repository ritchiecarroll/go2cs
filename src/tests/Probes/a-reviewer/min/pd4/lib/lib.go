package lib

type Base struct {
	id   int
	Name string
}
type Def Base
type Def2 Def

func NewBase() Base { return Base{id: 1, Name: "base"} }
func NewDef() Def   { return Def{id: 2, Name: "def"} }
func NewDef2() Def2 { return Def2{id: 3, Name: "def2"} }
func IDs(b Base, d Def, d2 Def2) (int, int, int) { return b.id, d.id, d2.id }
