package lib

import "example.com/probe/lib2"

type base struct{ ID, V int }
type mid struct{ base }
type Top struct{ mid }
type Deep struct{ lib2.D4 }
type Def Top
type PT struct{ *mid }

func NewPT() PT { return PT{&mid{base{31, 32}}} }
