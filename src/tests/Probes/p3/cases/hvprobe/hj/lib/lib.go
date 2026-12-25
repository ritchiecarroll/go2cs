package lib

import "go/token"

func Line(p token.Pos) int { return int(p) }
