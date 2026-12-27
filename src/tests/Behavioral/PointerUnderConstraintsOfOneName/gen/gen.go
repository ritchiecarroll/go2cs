package gen

import (
	"PointerUnderConstraintsOfOneName/api"
	"PointerUnderConstraintsOfOneName/meta"
)

type Pod struct{ s string }

func NewPod(s string) *Pod  { return &Pod{s} }
func (p *Pod) Name() string { return "pod " + p.s }
func (p *Pod) Kind() string { return "pod kind " + p.s }

func Both[T api.Object, U meta.Object](t T, u U) string { return t.Name() + "/" + u.Kind() }
func Here(p *Pod) string                                { return api.Own(p) + meta.Own(p) + Both(p, p) }
