package main

func fc2[T ~struct{ X, Y int }](v T) T { p := point(v); p.X *= 2; return T(p) }
func c2() { println(fc2(point{1, 2}).X) }