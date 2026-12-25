// Package box declares a type named box with methods of its own over the ones it promotes.
package box

import (
	"fmt"

	"ps4/box/sub"
	"ps4/parts"
)

type box struct {
	parts.Base
	extra int
}

func (b box) Get(k string) string { return "boxed " + b.Base.Get(k) }
func (b *box) Put(k, v string)    { b.extra++; b.Base.Put(k, v+sub.Suffix()) }

type crate struct{ box }

func New(tag string) parts.Store { return &box{Base: parts.Base{Tag: tag}} }

func NewGetter(tag string) parts.Getter { return box{Base: parts.Base{Tag: tag}} }

func Run() []string {
	var out []string
	add := func(a ...any) { out = append(out, fmt.Sprint(a...)) }
	b := box{Base: parts.Base{Tag: "t"}}
	b.Put("a", "x")
	var ks parts.Store = &b
	var g parts.Getter = b
	var pg parts.Getter = &b
	ks.Put("b", "y")
	add(b.Get("a"), "|", (&b).Get("a"), "|", ks.Get("b"), "|", g.Get("a"), "|", pg.Get("b"))
	add(ks.Name(), "|", b.Name(), "|", b.extra, b.Count, "|", b.Base.Get("a"), "|", parts.Describe(&b), "|", parts.Ask(b), "|", parts.Ask(&b), "|", b.extra, b.Count)
	_, isStore := any(b).(parts.Store)
	_, isPtrStore := any(&b).(parts.Store)
	f, e, pe := b.Get, box.Get, (*box).Put
	pe(&b, "c", "z")
	add(isStore, isPtrStore, "|", f("c"), "|", e(b, "c"), "|", fmt.Sprintf("%T %T", b, &b), "|", b.extra, b.Count)
	c := crate{b}
	var cs parts.Store = &c
	cs.Put("e", "w")
	add(c.Get("e"), "|", cs.Get("e"), "|", cs.Name(), "|", c.extra, c.Count, b.extra, b.Count, "|", parts.Ask(c))
	return out
}
