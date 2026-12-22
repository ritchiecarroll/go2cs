package main

import (
	"fmt"

	"WitnessGenericInterface/lib"
)

// cfg is set through its pointer, so lib's interfaces are instantiated with T and its pointer.
type cfg struct{ v string }

func (c *cfg) Set(s string) { c.v = s }
func (c *cfg) Get() string  { return c.v }

type shouting struct{}

func (shouting) Make(s string) *cfg { return &cfg{s + "!"} }

func setters() {
	m := lib.NewMaker[cfg]()
	p := m.Make("x")
	fmt.Println(p.v, p.Get())
	fmt.Println(lib.Made[cfg, *cfg]{M: m}.Use("y"), lib.Made[cfg, *cfg]{M: shouting{}}.Use("z"))
}
