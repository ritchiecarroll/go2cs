// Package game is in a directory whose name is a number.
package game

import sevenzip "P3DA/3d-kit/7z"

type Board struct {
	Cells [2][2]int
	R     *sevenzip.Reader
}

func New() Board { return Board{R: sevenzip.Open(2)} }

func (b Board) Score() (n int) {
	for _, row := range b.Cells {
		for _, c := range row {
			n += c
		}
	}
	return n + len(b.R.Keys)
}
