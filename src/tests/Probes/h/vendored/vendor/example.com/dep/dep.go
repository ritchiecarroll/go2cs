package dep

import (
	"example.com/dep/internal/in"
	"example.com/dep/sub"
)

type T struct{ N int }

func (t T) String() string { return in.Name(t.N) + sub.Suffix }

type Shape interface{ Area() float64 }

var Hook func(T) T
