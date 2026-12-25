package lib

type Entry struct {
	K string
	N int
}

// A named slice, as x/text's colltab.ContractTrieSet ([]struct{...}).
type Set []Entry
