// Package dep has the array types another package defines its own over.
package dep

type Grid [2]int

type Board Grid

type Key [4]byte

func (g Grid) Sum() int { return g[0] + g[1] }

func Same(g Grid, u [2]int) bool { return g == u }

func SameBoard(b Board, u [2]int) bool { return u == b }
