package lib

import (
	"go/scanner"
	"go/token"
	"testing"
)

type stub struct {
	base  int
	token token.Pos
}

func (s stub) At(p token.Pos) int { return s.base + Line(p) + Line(s.token) }

func (s stub) Errs() scanner.ErrorList { return nil }

func TestAt(t *testing.T) {
	if (stub{base: 1}).At(2) != 3 || len(stub{}.Errs()) != 0 {
		t.Fatal("at")
	}
}
