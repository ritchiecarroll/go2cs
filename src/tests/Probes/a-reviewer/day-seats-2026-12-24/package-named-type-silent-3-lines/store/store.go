// Package store declares a type named store that overrides every method of the interface it embeds.
package store

import (
	"fmt"

	"ps5/parts"
	"ps5/store/kinds"
)

type store struct {
	parts.Getter
	hits int
}

func (s store) Get(k string) string { return "wrapped " + s.Getter.Get(k) + kinds.Suffix() }

type full struct {
	parts.Store
	hits int
}

func (f full) Get(k string) string { return "full " + f.Store.Get(k) }
func (f full) Put(k, v string)     { f.Store.Put(k, v+kinds.Suffix()) }
func (f full) Name() string        { return "full " + f.Store.Name() }

func New(n string) parts.Getter { return store{Getter: parts.NewMem(n)} }

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	m := parts.NewMem("m")
	m.Put("a", "x")
	s := store{Getter: m}
	var g parts.Getter = s
	var pg parts.Getter = &s
	add(s.Get("a"), "|", (&s).Get("a"), "|", g.Get("a"), "|", pg.Get("a"), "|", parts.Ask(s), "|", parts.Ask(&s), "|", s.Getter.Get("a"))
	f := full{Store: m}
	var fs parts.Store = f
	fs.Put("b", "y")
	add(f.Get("b"), "|", fs.Get("b"), "|", fs.Name(), "|", parts.Describe(f), "|", parts.Describe(&f), "|", parts.Ask(f))
	return out
}
