package mid

import "dd3/lib"

// W is another package's struct over lib's.
type W struct {
	lib.X
	N int
}

type PW struct{ *lib.B }
