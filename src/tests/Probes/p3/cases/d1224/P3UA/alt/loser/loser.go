// Package loser is a second package of that name.
package loser

type Thing struct{ N int }

func Make(n int) Thing { return Thing{N: n} }
