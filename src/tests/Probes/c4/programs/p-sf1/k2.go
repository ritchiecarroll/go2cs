package main

import "sf1/lib"
type Ak struct{ n int }
type Bk struct{ lib.Base }
type Tk struct { *Ak; lib.Str; *Bk }
func k2() { var d lib.Decr = Tk{&Ak{}, lib.Str{}, &Bk{}}; println(d.Dec()) }