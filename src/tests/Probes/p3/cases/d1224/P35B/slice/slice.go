package slice

type View struct{ N int }

func (v View) Name() string { return "view" }
func (v *View) Grow()       { v.N++ }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Name() string { return "pair" }
