// Package lib declares arrays that other packages define types over.
package lib

// Key is an array of a basic type.
type Key [4]byte

// Grid is an array of arrays.
type Grid [2][2]int

// Item is a named element.
type Item struct{ N int }

// Items is an array of a named struct.
type Items [2]Item
