package lib

import "chainpin/lib2"

type Decoder interface{ Decode() string }

type chainHolder struct{ lib2.Inner }

type Chain struct{ chainHolder }

func NewChain(s string) Chain { return Chain{chainHolder{lib2.NewInner(s)}} }
