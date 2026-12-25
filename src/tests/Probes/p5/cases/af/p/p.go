package p

type inner = struct{ X int }

type Inner = inner

type Outer = struct {
	In Inner
	Y  int
}

func New() any { o := Outer{In: Inner{X: 3}}; return o.In.X }
