// Package lib plays x/text's colltab: a named slice of a struct, the base another package defines its own
// sort wrapper over.
package lib

type Entry struct {
	K string
	N int
}

// Name is a map key of the package's own.
type Name string

// Set plays colltab.ContractTrieSet.
type Set []Entry

func (s Set) Total() int {
	t := 0
	for _, e := range s {
		t += e.N
	}
	return t
}
