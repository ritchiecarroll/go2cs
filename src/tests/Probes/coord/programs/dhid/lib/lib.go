package lib

import "errors"

type hid interface{ Hid() string }

type impl struct{ s string }

func (i impl) Hid() string { return i.s }

// X embeds the package's own unexported interface, B the predeclared error, C a hidden struct.
type X struct{ hid }

func NewX(s string) X { return X{impl{s}} }

type B struct{ error }

func NewB(s string) B { return B{errors.New(s)} }

type common struct{ n int }

func (c *common) Add(k int) int { c.n += k; return c.n }

func (c common) Get() int { return c.n }

type C struct {
	common
	Name string
}

func (c *C) Own() string { return "own " + c.Name }

type Deep struct{ X }

func NewDeep(s string) Deep { return Deep{NewX(s)} }

type mid2 struct{ hid }

type Box2 struct{ mid2 }

func NewBox2(s string) Box2 { return Box2{mid2{impl{s}}} }

type Namer interface{ Name() string }

type mid struct{ Namer }

type Box struct{ mid }

func (i impl) Name() string { return "name " + i.s }

func NewBox(s string) Box { return Box{mid{impl{s}}} }
