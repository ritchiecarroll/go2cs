package p

type inner = struct{ X int }

type Inner = inner

type Outer = struct {
	In Inner
	Y  int
}

func New() Outer { return Outer{In: Inner{X: 3}} }
