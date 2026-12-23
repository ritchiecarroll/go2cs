// Package lib has the same shapes in a package of its own.
package lib

type Plain interface {
	Decode() string
	Take() int
}

type V struct{ Name string }

func (v V) Decode() string { return "V.Decode " + v.Name }
func (v V) Take() int      { return len(v.Name) }

// Wrap has Take of its own and Decode from the interface.
type Wrap struct{ Plain }

func (Wrap) Take() int { return 90 }

// Middle has both one level down, Decode two.
type Middle struct{ Wrap }

// Hidden reaches the same through a name no other package can write.
type hidden struct{ Wrap }
type Hidden struct{ hidden }

func NewHidden(p Plain) Hidden { return Hidden{hidden{Wrap{p}}} }
