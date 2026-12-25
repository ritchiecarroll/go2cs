package lib

type Base struct {
	id   int
	Name string
}
type Def Base

func NewDef() Def  { return Def{id: 2, Name: "def"} }
func ID(d Def) int { return d.id }
