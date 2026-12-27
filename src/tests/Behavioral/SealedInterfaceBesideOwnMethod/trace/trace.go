// Package trace takes emb's interface into one of its own.
package trace

import "SealedInterfaceBesideOwnMethod/emb"

type Span interface {
	emb.Span
	Name() string
	End()
}

type impl struct {
	emb.Base
	name string
}

func (i *impl) Name() string { return i.name }
func (i *impl) End()         {}

func New(name string) Span { return &impl{name: name} }
