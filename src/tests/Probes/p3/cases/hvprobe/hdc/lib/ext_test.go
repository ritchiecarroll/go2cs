package lib_test

import (
	"go/token"
	"testing"

	"example.test/hdc/lib"
)

type probe struct{ n int }

func (p probe) Pos() token.Pos { return token.Pos(p.n) }

func TestLine(t *testing.T) {
	if lib.Line(probe{4}.Pos()) != 4 {
		t.Fatal("line")
	}
}
