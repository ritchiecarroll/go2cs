package chn

import "testing"

type board Grid

func TestIn(t *testing.T) {
	b := board{1, 2}
	if b == [2]int{} || [2]int{1, 2} != b || b != board([2]int{1, 2}) {
		t.Fatal(b)
	}
	a := [2]int(b)
	a[0] = 9
	if b[0] != 1 || Sum(Grid(b)) != 3 {
		t.Fatal(a, b)
	}
	for _, x := range []board{{1, 2}, a} {
		if x[1] != 2 {
			t.Fatal(x)
		}
	}
}
