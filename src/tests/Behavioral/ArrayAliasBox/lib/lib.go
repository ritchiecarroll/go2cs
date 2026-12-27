// Package lib declares array aliases that another package's locals use.
package lib

type Hash = [3]byte

type ID [3]byte

type IDAlias = ID

func Fill(h *Hash) { h[0], h[2] = 7, 9 }
