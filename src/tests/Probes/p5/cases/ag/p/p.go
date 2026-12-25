package p

type inner = struct {
	X int
	P [4]byte
}

type Outer = struct {
	In inner
	Y  int
}

func New() any { o := Outer{In: inner{X: 3}}; return o.In.X }
