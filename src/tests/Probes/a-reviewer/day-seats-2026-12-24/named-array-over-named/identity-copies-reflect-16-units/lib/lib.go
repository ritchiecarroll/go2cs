// Package lib has named arrays for another package to define types over.
package lib

import "fmt"

type ID [16]byte

func (id ID) String() string     { return fmt.Sprintf("%x-%x", id[:2], id[14:]) }
func (id *ID) Set(i int, b byte) { id[i] = b }

type Grid [2][3]int

func New(b byte) ID {
	var id ID
	for i := range id {
		id[i] = b + byte(i)
	}
	return id
}
