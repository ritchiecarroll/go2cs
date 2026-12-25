package lib

type I interface{ m() string }
type T struct{ N int }

func (T) m() string { return "lib.m" }
func CallM(i I) string { return i.m() }
