// Package store declares a type named store with methods of its own over the ones it promotes.
package store

import (
	"fmt"

	"ps2/parts"
	"ps2/store/kinds"
)

type store struct {
	parts.Store
	hits int
}

func (s store) Get(k string) string { return "wrapped " + s.Store.Get(k) }
func (s *store) Put(k, v string)    { s.hits++; s.Store.Put(k, v+kinds.Suffix()) }

func New(n string) parts.Store { return &store{Store: parts.NewMem(n)} }

func NewGetter(n string) parts.Getter {
	s := store{Store: parts.NewMem(n)}
	s.Store.Put("q", "val")
	return s
}

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	s := store{Store: parts.NewMem("m")}
	s.Put("a", "x")
	var ks parts.Store = &s
	var g parts.Getter = s
	var pg parts.Getter = &s
	ks.Put("b", "y")
	add(s.Get("a"), "|", (&s).Get("a"), "|", ks.Get("b"), "|", g.Get("a"), "|", pg.Get("b"), "|", g.Get("b"))
	add(ks.Name(), "|", s.Name(), "|", s.hits, "|", s.Store.Get("a"), "|", parts.Describe(&s), "|", parts.Ask(s), "|", parts.Ask(&s), "|", s.hits)
	_, isStore := any(s).(parts.Store)
	_, isPtrStore := any(&s).(parts.Store)
	_, isGetter := any(s).(parts.Getter)
	f, e, pe := s.Get, store.Get, (*store).Put
	pe(&s, "c", "z")
	add(isStore, isPtrStore, isGetter, "|", f("c"), "|", e(s, "c"), "|", fmt.Sprintf("%T %T", s, &s), "|", s.hits)
	return out
}
