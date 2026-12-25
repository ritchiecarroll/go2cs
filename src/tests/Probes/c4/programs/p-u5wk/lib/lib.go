package lib

import "u5wk/lib2"

type chainHolder struct{ lib2.Inner }
type Chain struct{ chainHolder }

func (c Chain) Decode() string { return c.chainHolder.Decode() }
func New() Chain               { return Chain{chainHolder{lib2.New()}} }
