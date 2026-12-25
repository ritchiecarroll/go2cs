package lib

type X1 struct {
	X int
	Y int
}
type Two struct{ X1 }
type X2 struct{ X1 }
type Three struct{ X2 }

type Args struct{ Name string }
type MapArgs struct{ Args }
type Far struct{ MapArgs }
