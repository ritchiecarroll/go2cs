// Package pos is imported by a path that ends in v2, as github.com/hashicorp/hcl/v2 is.
package pos

import "fmt"

// Pos has the fields of lib's unnamed struct.
type Pos struct{ Line, Column int }

func (p Pos) String() string { return fmt.Sprintf("<%d,%d>", p.Line, p.Column) }

// Range has two of them (hcl.Range).
type Range struct{ Start, End Pos }

// Data has the fields of lib.Row's unnamed struct.
type Data struct {
	Cells [2]int
	Tags  []string
}
