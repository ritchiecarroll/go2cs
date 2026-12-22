// Package events mints its own witness over metav1's pointer type, beside imports that make the names in its
// package_info.cs ambiguous: go/token puts a namespace named go inside the root one, and the standard flag shares its
// name with a package of metav1's namespace.
package events

import (
	"flag"
	"go/token"

	metaflag "WitnessForeignMethodHost/apimachinery/meta/flag"
	metav1 "WitnessForeignMethodHost/apimachinery/meta/v1"
)

type Named interface {
	comparable

	GetName() string
}

type Queue[T Named] struct{ items []T }

func (q *Queue[T]) Add(item T) { q.items = append(q.items, item) }

// Names calls the element's method, so Queue carries the witness.
func (q *Queue[T]) Names() string {
	s := ""
	for _, item := range q.items {
		s += item.GetName() + ";"
	}
	return s
}

func Run() string {
	q := &Queue[*metav1.ObjectMeta]{}
	q.Add(&metav1.ObjectMeta{Name: "x"})
	q.Add(&metav1.ObjectMeta{Name: "y"})

	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	n := fs.Int(metaflag.Long("n"), 3, "")
	if err := fs.Parse([]string{"-name", "7"}); err != nil {
		return err.Error()
	}

	if *n != 7 || !token.IsKeyword("func") {
		return "?"
	}

	return q.Names() + metaflag.Long("ns")
}
