package app

import (
	"testing"

	"example.com/lockdl/lib"
)

type labeled interface{ Name() string }

func TestFirst(t *testing.T) {
	var x labeled = &lib.S{N: "abcd"}
	if First() != "abc" || x.Name() != "abcd" || lib.Total([]*lib.S{{N: "ab"}}) != 2 {
		t.Fatal("names")
	}
}
