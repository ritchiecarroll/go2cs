package lib

import "BoundPastHiddenEmbed/chained/lib2"

type chainHolder struct{ lib2.Inner }
type Chain struct{ chainHolder }

func New(s string) Chain { return Chain{chainHolder{lib2.NewInner(s)}} }

type deepHolder struct{ lib2.Deep }
type DeepChain struct{ deepHolder }

type pHolder struct{ *lib2.PDeep }
type PChain struct{ pHolder }

func NewP(n int) PChain { p := lib2.NewPDeep(n); return PChain{pHolder{&p}} }
