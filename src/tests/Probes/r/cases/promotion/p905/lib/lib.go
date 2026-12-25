package lib

import "q5/lib2"

// Go's Decode is the one a level down; Inner's V is two down.
type T1 struct {
	lib2.Inner
	*lib2.P
}
type T2 struct {
	lib2.Inner
	*lib2.U
}
type T3 struct {
	*lib2.U
	*lib2.Inner
}
type T4 struct {
	lib2.Inner
	lib2.P
}
type T5 struct {
	lib2.Inner
	lib2.U
}
type T6 struct {
	lib2.Inner
	lib2.Decoder
}
