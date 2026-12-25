package main

import (
	"fmt"

	"example.com/x6/lib"
)

type tag struct{ n int }

func (t tag) Label() string { return fmt.Sprint("tag", t.n) }
func (t tag) Size() int     { return t.n }

func main() {
	_, ok := lib.ViaAlias(tag{1}).(lib.Holder[tag])
	fmt.Println(ok)
	_, ok = lib.ViaAlias(tag{1}).(lib.Alias[tag])
	fmt.Println(ok)
	m, ok := lib.ViaIndex(tag{1}).(map[string]*lib.Holder[tag])
	fmt.Println(ok, len(m))
}
