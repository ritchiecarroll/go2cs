package lib

import (
	"fmt"
	"go/token"
)

type Mark struct{ P token.Pos }

func (m Mark) String() string { return fmt.Sprint(int(m.P)) }

func Line(p token.Pos) int { return int(p) }
