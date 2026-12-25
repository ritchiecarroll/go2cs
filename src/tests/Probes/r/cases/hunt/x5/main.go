package main

import (
	"fmt"

	"example.com/x5/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	t := tag{1}
	l := lib.Local(t)
	fmt.Println(lib.Wider(t) == l, lib.Other(t) == l, lib.WiderIs(t, l), lib.IsLocal(t, lib.Wider(t)))
	c, ok := lib.Chan(t).(chan lib.Holder[tag])
	fmt.Println(ok, (<-c).First())
	f, ok := lib.Func(t).(func() lib.Holder[tag])
	fmt.Println(ok, f().First())
	m, ok := lib.Nested(t).(map[string][]*lib.Holder[tag])
	fmt.Println(ok, m["k"][0].First())
	a, ok := lib.ViaAlias(t).(lib.Holder[tag])
	fmt.Println(ok, a.First())
	fmt.Printf("%T %T\n", l, lib.Nested(t))
}
