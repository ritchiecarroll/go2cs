package mid

import "P3PB/liba"

type Inner struct{ Name string }
type Near struct{ Inner }

// Both picks Near's Name (two) over Far's (three).
type Both struct {
	liba.Far
	Near
}

func (b Both) Which() string { return b.Name }
