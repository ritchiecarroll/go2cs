// Package c has structs with the methods of both packages.
package c

import (
	"ForeignPromotionAtRunTime/whose/a"
	"ForeignPromotionAtRunTime/whose/b"
)

type U struct {
	a.T
	b.I
	b.W
}

type H struct{ b.W }
