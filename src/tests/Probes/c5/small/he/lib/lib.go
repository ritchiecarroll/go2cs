package lib

type Args struct{ Name string }
type MapArgs struct{ Args }
type Far struct{ MapArgs }
type Meta struct{ Name string }
type Base struct {
	Name string
	id   int
}
type Def Base
type low struct{ ID int }
type Top struct{ low }
type base struct{ low }
type hid base
type Pub struct{ hid }
