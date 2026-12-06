package dtpflib

// S holds a reference; D is a defined type over it, declared in another package from the one reaching it.
type S struct {
	X int
	P *int
}

type D S
