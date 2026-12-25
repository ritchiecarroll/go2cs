package lib

import "testing"

type stub struct{ base int }

func (s stub) At(p int) int { return s.base + Line(p) }

func TestAt(t *testing.T) {
	if (stub{base: 1}).At(2) != 4 {
		t.Fatal("at")
	}
}
