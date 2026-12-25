package main

import "sf1/lib"

type vi8 struct{}

func (vi8) String() string { return "vi8" }

func Text[S interface{ String() string }](s S) string { return lib.Describe(s) }
func i8()                                             { println(Text(vi8{})) }
