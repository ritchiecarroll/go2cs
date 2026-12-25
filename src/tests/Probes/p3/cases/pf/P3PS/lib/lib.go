package lib

type G struct {
	Label string
	Count int
	Tags  []string
	Arr   [2]int
}

type Mid struct{ G }
type Args struct{ Mid }
type Def Args
type Def2 Def

func NewDef2(s string) Def2 { return Def2{Mid{G{Label: s, Count: 1}}} }

type PDef struct{ *G }
type PD PDef

func NewPD(s string) PD { return PD{&G{Label: s, Count: 5}} }
