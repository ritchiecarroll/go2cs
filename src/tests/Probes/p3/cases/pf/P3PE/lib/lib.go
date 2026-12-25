package lib

type Args struct {
	Name  string
	Count int
}

func (a Args) Hello() string    { return "lib hello " + a.Name }
func (a *Args) SetName(s string) { a.Name = s }

type MapArgs struct{ Args }

type Far struct{ MapArgs }

// PFar reaches Args through a pointer.
type PFar struct{ *MapArgs }

// DFar is a defined type over Far: its fields are its own, at Far's depths.
type DFar Far

// Near1 has Name directly.
type Near1 struct{ Name string }

// Two holds X at two depths below it; Three at three.
type X1 struct{ X int }
type Two struct{ X1 }
type X2 struct{ X1 }
type Three struct{ X2 }

func NewPFar(name string) PFar { return PFar{&MapArgs{Args{Name: name}}} }
