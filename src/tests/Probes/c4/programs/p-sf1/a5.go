package main

type U5[T any] struct { F struct{ X T } }
func a5() { var u U5[int]; var p *struct{ X int } = &u.F; p.X = 3; println(u.F.X) }