package lib

import (
	"go/token"
	"testing"
)

type stub struct{ base int }

func (s stub) At(p token.Pos) int { return s.base + Line(int(p)) }

func TestAt(t *testing.T) {
	if (stub{base: 1}).At(2) != 4 {
		t.Fatal("at")
	}
}
