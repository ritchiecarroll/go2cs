package p

type inner = struct{ X int }

type Outer = struct {
	In inner
	Y  int
}

func New() Outer { return Outer{In: inner{X: 3}} }
