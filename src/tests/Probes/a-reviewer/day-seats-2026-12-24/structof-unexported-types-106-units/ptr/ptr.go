// Package ptr declares a type named ptr with methods of its own over the ones it promotes.
package ptr

import (
	"fmt"

	"ps1/parts"
	"ps1/ptr/sub"
)

type ptr struct {
	*parts.Base
	extra int
}

func (p ptr) Get(k string) string { return "pointed " + p.Base.Get(k) }
func (p *ptr) Put(k, v string)    { p.extra++; p.Base.Put(k, v+sub.Suffix()) }

type outer struct{ *ptr }

func New(tag string) parts.Store { return &ptr{Base: &parts.Base{Tag: tag}} }

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	p := ptr{Base: &parts.Base{Tag: "t"}}
	p.Put("a", "x")
	var ks parts.Store = &p
	var g parts.Getter = p
	ks.Put("b", "y")
	add(p.Get("a"), "|", (&p).Get("a"), "|", ks.Get("b"), "|", g.Get("a"))
	add(ks.Name(), "|", p.Name(), "|", p.extra, p.Count, "|", parts.Describe(&p), "|", parts.Ask(p), "|", parts.Ask(&p), "|", p.extra, p.Count)
	_, isStore := any(p).(parts.Store)
	_, isPtrStore := any(&p).(parts.Store)
	add(isStore, isPtrStore, "|", fmt.Sprintf("%T %T", p, &p))
	o := outer{&p}
	var os parts.Store = o
	os.Put("e", "w")
	add(o.Get("e"), "|", os.Get("e"), "|", os.Name(), "|", o.extra, o.Count, "|", parts.Ask(o), "|", parts.Ask(&o))
	return out
}
