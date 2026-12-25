package a

import "example.com/dep"

type Square struct{ dep.T }

func (s Square) Area() float64 { return float64(s.N * s.N) }
