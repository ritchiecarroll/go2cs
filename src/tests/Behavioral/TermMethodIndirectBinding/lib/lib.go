package lib

import (
	"fmt"
	"strings"
)

// A constraint with a type term and a method, and a generic function over a slice of it, declared here
// and instantiated only by an importer: at the importer's own type, the importer records the pair; at
// Mark, this package's type, only this package can implement the constraint on it, so it records it.
type Shower interface {
	~int
	String() string
}

func Join[T Shower](xs []T) string {
	parts := []string{}
	for _, x := range xs {
		parts = append(parts, x.String())
	}
	return strings.Join(parts, "+")
}

type Mark int

func (m Mark) String() string { return fmt.Sprintf("s%d", int(m)) }
