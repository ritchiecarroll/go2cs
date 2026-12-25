// Package lib writes one unnamed struct type in exported fields of unexported structs, in two files.
package lib

type impl struct {
	Pos  struct{ Line, Col int }
	Src  interface{ Read() string }
	name string
}

func New() *impl { return &impl{Pos: struct{ Line, Col int }{1, 2}, name: "impl"} }

var Hidden = impl{name: "hidden"}

type Wrap struct{ F *impl }

type inner struct{ At struct{ Line, Col int } }

type Pub struct{ inner }

func Take(f func(*impl) int) int { return f(New()) }
