package u_test

import (
	"testing"

	u "P53U"
)

func TestExternal(t *testing.T) {
	p := &u.Node{N: 1}
	x := (p)
	x.N++
	if u.Alias((p)).N != 3 || u.Same((p)) != p {
		(t).Fatal("external")
	}
}
