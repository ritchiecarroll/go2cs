package lib

import (
	"fmt"
	"go/token"
	"testing"
)

type stub struct{ base int }

func (s stub) At(p token.Pos) int { return s.base + Line(p) }

// The internal test is the first to use Mark as a fmt.Stringer and as an error-like value.
type namer interface{ String() string }

func TestAt(t *testing.T) {
	var n namer = Mark{P: 7}
	var s fmt.Stringer = &Mark{P: 8}
	if (stub{base: 1}).At(2) != 3 || n.String() != "7" || s.String() != "8" {
		t.Fatal("at")
	}
}
