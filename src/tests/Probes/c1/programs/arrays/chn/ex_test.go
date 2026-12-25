package chn_test

import (
	"testing"

	"chn"
)

type board Grid
type Grid chn.Grid

func TestEx(t *testing.T) {
	b := board{1, 2}
	if b == [2]int{} || [2]int{1, 2} != b {
		t.Fatal(b)
	}
	if g := Grid(b); g != [2]int(b) || chn.Sum(chn.Grid(g)) != 3 {
		t.Fatal(g)
	}
}
