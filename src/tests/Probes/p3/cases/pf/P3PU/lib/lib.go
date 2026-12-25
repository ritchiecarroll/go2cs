package lib

type Speaker interface{ Speak() string }

type En struct{ W string }

func (e En) Speak() string { return "en:" + e.W }

type Base struct {
	Speaker
	Vol int
}

type Def Base
type Def2 Def

func NewDef(w string) Def { return Def{En{w}, 3} }
