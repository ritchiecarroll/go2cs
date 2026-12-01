// Package lib holds a struct with a fixed-size array that another package embeds and leaves out of a keyed literal.
package lib

type Inner struct {
	V [2]int
}
