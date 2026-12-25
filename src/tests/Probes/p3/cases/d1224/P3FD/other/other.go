package other

import "P3FD/lib"

type Key struct {
	Code  int
	Text  string
	Cells [3]int
	Tags  []string
	In    lib.Inner
}

type Event Key

func (e Event) String() string { return "event " + e.Text }

type Deep Event

type Theirs lib.Press

func (t Theirs) String() string { return "theirs " + t.Text }
