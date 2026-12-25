package u

import "testing"

func TestAlias(t *testing.T) {
	p := &Node{N: 1}
	q := Alias((p))
	y := (q)
	y.N++
	if !isSame((p), (q)) || p.N != 3 {
		(t).Fatalf("got %d", p.N)
	}
	if AsNamer((p)).Name() != "node" {
		t.Fatal("namer")
	}
}
