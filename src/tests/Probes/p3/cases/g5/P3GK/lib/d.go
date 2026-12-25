package lib

import (
	"fmt"

	"P3GK/mk"
)

type both struct{ mk.Mixed }

func (b *both) Extra() int { return 1 }

// D reads a promoted method that names a type of one/stats and a type of two/stats.
func D() {
	b := &both{mk.NewMixed()}
	fmt.Println("d:", b.Mix(mk.OneHolder{T: "four"}.H()).Count(), b.Extra())
}
