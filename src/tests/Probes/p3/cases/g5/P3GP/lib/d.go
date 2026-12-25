package lib

import (
	"fmt"

	"P3GP/mk"
)

// both promotes two methods that each name a type of one/stats and a type of two/stats; this file imports neither.
type both struct {
	mk.Mixed
	n int
}

func (b *both) Other() string { b.n++; return "both" }

func D() {
	b := &both{mk.NewMixed(), 0}
	var m mk.Mixed = b
	fmt.Println("d:", m.Mix(mk.OneHolder{T: "four"}.H()).Count(), b.Back(mk.NewFixed()).Tag(), m.Other(), b.n)
}
