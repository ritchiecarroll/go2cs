// ForeignPtrEmbedIfaceStd guards Go's depth rule for a METHOD promoted from a
// standard-library embed when the same package also provides that method one level
// deeper (FOUND 3). The sibling ForeignPtrEmbedIfaceUser covers a module-local
// foreign embed; this one uses stdlib types, so it needs no library project.
//
// Go selects the SHALLOWER method: time.Time.Year and (*strings.Builder).Len, both at
// depth 1, against deep.Year and deep.Len at depth 2. Before the cure the interface
// adapters forwarded to the deeper local method (`this.Year()`, `m_box.Len()`), so the
// program compiled and answered 100 and 200 where Go answers 2024 and 3 (silent).
//
//	A. value embed, value method, cast by value and by pointer.
//	B. value embed, POINTER method, cast by pointer.
package main

import (
	"fmt"
	"strings"
	"time"
)

type deep struct{ n int }

func (d deep) Year() int { return 100 }
func (d deep) Len() int  { return 200 }

type mid struct{ deep }

// A: foreign non-generic value embed with a value method, beside a deeper local Year.
type outerA struct {
	time.Time
	mid
}

// B: foreign non-generic value embed with a pointer method (Len), beside a deeper local Len.
type outerB struct {
	strings.Builder
	mid
}

type yearer interface{ Year() int }
type lener interface{ Len() int }

func main() {
	a := outerA{Time: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)}
	var y yearer = a
	var yp yearer = &a
	fmt.Println("A direct:", a.Year(), "value:", y.Year(), "pointer:", yp.Year())

	b := outerB{}
	b.WriteString("abc")
	var l lener = &b
	fmt.Println("B direct:", b.Len(), "pointer:", l.Len())
}
