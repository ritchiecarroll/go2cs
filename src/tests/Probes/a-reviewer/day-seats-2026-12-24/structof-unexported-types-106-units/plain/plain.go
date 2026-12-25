// Package plain declares a type named plain with methods of its own over the ones it promotes.
package plain

import (
	"fmt"

	"ps1/parts"
	"ps1/plain/sub"
)

type holder struct {
	parts.Store
	hits int
}

func (s holder) Get(k string) string { return "wrapped " + s.Store.Get(k) }
func (s *holder) Put(k, v string)    { s.hits++; s.Store.Put(k, v+sub.Suffix()) }

type carton struct {
	parts.Base
	extra int
}

func (b carton) Get(k string) string { return "boxed " + b.Base.Get(k) }
func (b *carton) Put(k, v string)    { b.extra++; b.Base.Put(k, v+sub.Suffix()) }

type arrow struct {
	*parts.Base
	extra int
}

func (p arrow) Get(k string) string { return "pointed " + p.Base.Get(k) }

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	s := holder{Store: parts.NewMem("m")}
	s.Put("a", "x")
	var ks parts.Store = &s
	var g parts.Getter = s
	ks.Put("b", "y")
	add(s.Get("a"), "|", ks.Get("b"), "|", g.Get("a"), "|", ks.Name(), "|", parts.Describe(&s), "|", parts.Ask(s), "|", s.hits)
	b := carton{Base: parts.Base{Tag: "t"}}
	b.Put("a", "x")
	var bs parts.Store = &b
	bs.Put("b", "y")
	add(b.Get("a"), "|", bs.Get("b"), "|", bs.Name(), "|", parts.Describe(&b), "|", parts.Ask(b), "|", b.extra, b.Count)
	p := arrow{Base: &parts.Base{Tag: "t"}}
	p.Put("a", "x")
	var ps parts.Store = p
	ps.Put("b", "y")
	add(p.Get("a"), "|", ps.Get("b"), "|", ps.Name(), "|", parts.Describe(p), "|", parts.Ask(&p), "|", p.extra, p.Count)
	return out
}
